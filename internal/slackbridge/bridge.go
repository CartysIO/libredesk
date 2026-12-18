// Package slackbridge mirrors Libredesk conversations into Slack threads (Clyr fork addition).
//
// Each conversation gets one thread in a Slack channel. Customer messages, private notes and agent
// replies are posted into it, and the thread root shows the conversation's status. A plain reply in the
// thread becomes a private note by the agent whose email matches the Slack user. A reply that mentions
// the bridge's bot becomes a reply to the customer.
//
// All work runs on one worker goroutine, in the order it was queued. A note that the bridge creates
// queues its own message.created event, and that event runs only after the bridge has recorded the
// note as coming from Slack, so the bridge does not post it back.
package slackbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/abhinavxd/libredesk/internal/attachment"
	cmodels "github.com/abhinavxd/libredesk/internal/conversation/models"
	mmodels "github.com/abhinavxd/libredesk/internal/media/models"
	umodels "github.com/abhinavxd/libredesk/internal/user/models"
	wmodels "github.com/abhinavxd/libredesk/internal/webhook/models"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/volatiletech/null/v9"
	"github.com/zerodha/logf"
)

const (
	defaultQueueSize = 1000
	userCacheTTL     = time.Hour
	jobTimeout       = 2 * time.Minute

	reactionNote  = "memo"
	reactionReply = "outbox_tray"
)

// ErrQueueFull means a Slack event was not queued. The HTTP handler answers with an error, so Slack retries.
var ErrQueueFull = errors.New("slack bridge queue is full")

// Config holds the bridge settings from the [slack] config section.
type Config struct {
	BotToken      string
	SigningSecret string
	// ChannelID is the Slack channel that holds the conversation threads.
	ChannelID string
	// AIBotID is the bot_id of the Slack AI agent. Its messages are handled as the agent AIAgentEmail.
	AIBotID      string
	AIAgentEmail string
	// AgentEmailAliases maps a Slack account email to the Libredesk agent email, for agents whose
	// Slack account uses another address. Keys and values are lowercase. See ParseEmailAliases.
	AgentEmailAliases map[string]string
	// AllowedBots maps a Slack bot_id (B...) or bot user ID (U.../W...) to the email of the Libredesk
	// agent its thread replies are added as. Any other bot is ignored. See ParseAllowedBots.
	AllowedBots map[string]string
	// APIURL overrides the Slack Web API base URL (tests).
	APIURL    string
	QueueSize int
}

// ParseEmailAliases reads "slack@example.com=agent@example.com, other@x.com=agent2@x.com" into a
// lowercase map. Malformed pairs are returned as an error so a typo is not silently ignored.
func ParseEmailAliases(s string) (map[string]string, error) {
	out := map[string]string{}
	for _, pair := range strings.Split(s, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		from, to, ok := strings.Cut(pair, "=")
		from, to = strings.ToLower(strings.TrimSpace(from)), strings.ToLower(strings.TrimSpace(to))
		if !ok || !plainEmail(from) || !plainEmail(to) {
			return nil, fmt.Errorf("invalid slack agent email alias %q: want slack-email=agent-email", pair)
		}
		out[from] = to
	}
	return out, nil
}

// ParseAllowedBots reads "U0123=bot@example.com, B0456=other@example.com" into a map of Slack bot_id
// or bot user ID (uppercase) to agent email (lowercase). Malformed pairs are returned as an error.
func ParseAllowedBots(s string) (map[string]string, error) {
	out := map[string]string{}
	for _, pair := range strings.Split(s, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		id, email, ok := strings.Cut(pair, "=")
		id, email = strings.ToUpper(strings.TrimSpace(id)), strings.ToLower(strings.TrimSpace(email))
		if !ok || !slackBotID(id) || !plainEmail(email) {
			return nil, fmt.Errorf("invalid slack allowed bot %q: want slack-bot-id=agent-email", pair)
		}
		out[id] = email
	}
	return out, nil
}

// slackBotID reports whether s looks like a Slack bot_id (B...) or user ID (U.../W...).
func slackBotID(s string) bool {
	if len(s) < 2 || !strings.ContainsRune("BUW", rune(s[0])) {
		return false
	}
	for _, r := range s[1:] {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// plainEmail reports whether s is one bare address: a single @ with text on both sides, no spaces,
// separators, quotes or brackets (an apostrophe, as in o'brien@, is allowed).
func plainEmail(s string) bool {
	if strings.ContainsAny(s, "=, <>\"\t") || strings.Count(s, "@") != 1 {
		return false
	}
	local, domain, _ := strings.Cut(s, "@")
	return local != "" && strings.Contains(domain, ".") && !strings.HasSuffix(domain, ".")
}

// Enabled reports whether the bridge has the settings it needs.
func (c Config) Enabled() bool {
	return c.BotToken != "" && c.SigningSecret != "" && c.ChannelID != ""
}

type conversationStore interface {
	GetConversation(id int, uuid, refNum string) (cmodels.Conversation, error)
	SendPrivateNote(media []mmodels.Media, senderID int, conversationUUID, content string, mentions []cmodels.MentionInput) (cmodels.Message, error)
	QueueReply(media []mmodels.Media, inboxID, senderID, contactID int, conversationUUID, content string, to, cc, bcc []string, sendFrom string, metaMap map[string]interface{}) (cmodels.Message, error)
}

type userStore interface {
	GetAgent(id int, email string) (umodels.User, error)
	GetAgentCachedOrLoad(id int) (umodels.User, error)
}

type mediaStore interface {
	Upload(fileName, contentType string, content io.ReadSeeker) (string, string, error)
	Insert(disposition null.String, fileName, contentType, contentID string, modelType null.String, uuid string, modelID null.Int, fileSize int, meta []byte, private bool, uploadedBy null.Int) (mmodels.Media, error)
	GetURL(uuid, contentType, fileName string) string
}

type settingStore interface {
	GetAppRootURL() (string, error)
}

// job is one unit of work for the worker.
type job struct {
	event wmodels.WebhookEvent
	data  any
	slack *slackEvent
}

// Manager runs the bridge.
type Manager struct {
	cfg      Config
	lo       *logf.Logger
	api      *slackAPI
	store    *store
	users    userStore
	media    mediaStore
	settings settingStore
	convs    conversationStore
	jobs     chan job

	// botUserID and botID are the bridge's own Slack identity, from auth.test.
	botUserID string
	botID     string
	// allowedBots is cfg.AllowedBots plus the legacy AIBotID entry.
	allowedBots map[string]string
	// botReplies holds, per thread, when bots last sent customer replies. Only the worker uses it.
	botReplies map[string]*botReplyWindow

	mu        sync.Mutex
	userCache map[string]cachedUser
}

type cachedUser struct {
	user    slackUser
	fetched time.Time
}

// New creates the bridge. Call SetConversationStore before Run.
func New(cfg Config, db *sqlx.DB, lo *logf.Logger, users userStore, media mediaStore, settings settingStore) (*Manager, error) {
	if !cfg.Enabled() {
		return nil, errors.New("slack bridge needs bot_token, signing_secret and channel_id")
	}
	st, err := newStore(db)
	if err != nil {
		return nil, err
	}
	size := cfg.QueueSize
	if size <= 0 {
		size = defaultQueueSize
	}
	allowed := map[string]string{}
	if cfg.AIBotID != "" {
		allowed[cfg.AIBotID] = cfg.AIAgentEmail
	}
	for id, email := range cfg.AllowedBots {
		allowed[id] = email
	}
	return &Manager{
		cfg:         cfg,
		lo:          lo,
		api:         newSlackAPI(cfg.BotToken, cfg.APIURL),
		store:       st,
		users:       users,
		media:       media,
		settings:    settings,
		jobs:        make(chan job, size),
		userCache:   map[string]cachedUser{},
		allowedBots: allowed,
		botReplies:  map[string]*botReplyWindow{},
	}, nil
}

// SetConversationStore sets the conversation manager. The bridge is built before it, because the
// conversation manager sends its events to the bridge.
func (m *Manager) SetConversationStore(c conversationStore) {
	m.convs = c
}

// SigningSecret returns the secret that signs Slack requests.
func (m *Manager) SigningSecret() string {
	return m.cfg.SigningSecret
}

// TriggerEvent queues a Libredesk event. It never blocks: when the queue is full the event is dropped
// and logged, the same as webhooks. The conversation manager calls it on the request path.
func (m *Manager) TriggerEvent(event wmodels.WebhookEvent, data any) {
	switch event {
	case wmodels.EventMessageCreated, wmodels.EventConversationCreated, wmodels.EventConversationStatusChanged,
		wmodels.EventConversationAssigned, wmodels.EventConversationUnassigned, wmodels.EventConversationTagsChanged,
		wmodels.EventConversationContactChanged:
	default:
		return
	}
	m.enqueue(job{event: event, data: data})
}

// HandleSlackEvent parses a verified Slack Events API body. It returns the challenge for a
// url_verification request; other events are queued.
func (m *Manager) HandleSlackEvent(body []byte) (challenge string, err error) {
	var env struct {
		Type      string     `json:"type"`
		Challenge string     `json:"challenge"`
		Event     slackEvent `json:"event"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "", fmt.Errorf("decoding slack event: %w", err)
	}
	switch env.Type {
	case "url_verification":
		return env.Challenge, nil
	case "event_callback":
		ev := env.Event
		if !m.enqueue(job{slack: &ev}) {
			return "", ErrQueueFull
		}
	}
	return "", nil
}

// enqueue queues a job. It returns false when the queue is full and the job was dropped.
func (m *Manager) enqueue(j job) bool {
	select {
	case m.jobs <- j:
		return true
	default:
		m.lo.Error("slack bridge queue is full, dropping event", "event", j.event)
		return false
	}
}

// Run processes queued work until ctx ends.
func (m *Manager) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-m.jobs:
			jctx, cancel := context.WithTimeout(ctx, jobTimeout)
			m.process(jctx, j)
			cancel()
		}
	}
}

func (m *Manager) process(ctx context.Context, j job) {
	defer func() {
		if r := recover(); r != nil {
			m.lo.Error("slack bridge job panicked", "event", j.event, "panic", r)
		}
	}()
	if m.convs == nil {
		m.lo.Error("slack bridge has no conversation store")
		return
	}
	var err error
	if j.slack != nil {
		err = m.handleSlack(ctx, *j.slack)
	} else {
		err = m.handleLibredesk(ctx, j.event, j.data)
	}
	if err != nil {
		m.lo.Error("slack bridge error", "event", j.event, "error", err)
	}
}

// ensureBotUserID loads the bot's Slack user ID (and bot_id) once. It is needed to detect @mentions
// of the bot and to recognise the bridge's own posts.
func (m *Manager) ensureBotUserID(ctx context.Context) string {
	if m.botUserID == "" {
		userID, botID, err := m.api.authTest(ctx)
		if err != nil {
			m.lo.Error("slack auth.test failed", "error", err)
			return ""
		}
		m.botUserID, m.botID = userID, botID
	}
	return m.botUserID
}

// slackUser returns a Slack user's profile, cached for an hour.
func (m *Manager) slackUser(ctx context.Context, id string) (slackUser, error) {
	m.mu.Lock()
	c, ok := m.userCache[id]
	m.mu.Unlock()
	if ok && time.Since(c.fetched) < userCacheTTL {
		return c.user, nil
	}
	u, err := m.api.userInfo(ctx, id)
	if err != nil {
		return slackUser{}, err
	}
	m.mu.Lock()
	m.userCache[id] = cachedUser{user: u, fetched: time.Now()}
	m.mu.Unlock()
	return u, nil
}

// ---- Libredesk -> Slack ----

func (m *Manager) handleLibredesk(ctx context.Context, event wmodels.WebhookEvent, data any) error {
	switch event {
	case wmodels.EventMessageCreated:
		var msg cmodels.Message
		switch v := data.(type) {
		case *cmodels.Message:
			msg = *v
		case cmodels.Message:
			msg = v
		default:
			return fmt.Errorf("unexpected message payload %T", data)
		}
		return m.postMessage(ctx, msg)
	case wmodels.EventConversationCreated:
		conv, ok := data.(cmodels.Conversation)
		if !ok {
			return fmt.Errorf("unexpected conversation payload %T", data)
		}
		_, _, err := m.ensureThread(ctx, conv, nil)
		return err
	default:
		uuid := conversationUUIDFromPayload(data)
		if uuid == "" {
			return nil
		}
		return m.UpdateRoot(ctx, uuid)
	}
}

func conversationUUIDFromPayload(data any) string {
	if p, ok := data.(map[string]any); ok {
		if s, ok := p["conversation_uuid"].(string); ok {
			return s
		}
	}
	return ""
}

// ensureThread returns the conversation's thread and posts its root when it has none.
// hadThread is true when the thread already existed.
func (m *Manager) ensureThread(ctx context.Context, conv cmodels.Conversation, rootPreview *cmodels.Message) (t thread, hadThread bool, err error) {
	t, ok, err := m.store.threadByConversation(conv.ID)
	if err != nil || ok {
		return t, ok, err
	}
	ts, err := m.api.postMessage(ctx, m.cfg.ChannelID, "", m.rootText(conv, rootPreview))
	if err != nil {
		return t, false, err
	}
	insertErr := m.store.insertThread(conv.ID, m.cfg.ChannelID, ts)
	saved, ok, err := m.store.threadByConversation(conv.ID)
	if insertErr == nil && err == nil && ok && saved.ThreadTS == ts {
		return thread{ConversationID: conv.ID, ChannelID: m.cfg.ChannelID, ThreadTS: ts, ConversationUUID: conv.UUID}, false, nil
	}
	// The root was not saved as this conversation's thread. Delete it, so no thread exists in Slack
	// that the bridge does not know about.
	if delErr := m.api.deleteMessage(ctx, m.cfg.ChannelID, ts); delErr != nil {
		m.lo.Error("deleting unsaved slack thread root", "conversation_id", conv.ID, "ts", ts, "error", delErr)
	}
	switch {
	case insertErr != nil:
		return t, false, insertErr
	case err != nil:
		return t, false, err
	case ok:
		return saved, false, nil
	}
	return t, false, fmt.Errorf("slack thread for conversation %d was not saved", conv.ID)
}

// UpdateRoot refreshes the thread root for one conversation. A missing thread is left alone.
func (m *Manager) UpdateRoot(ctx context.Context, conversationUUID string) error {
	conv, err := m.convs.GetConversation(0, conversationUUID, "")
	if err != nil {
		return err
	}
	t, ok, err := m.store.threadByConversation(conv.ID)
	if err != nil || !ok {
		return err
	}
	preview, err := m.firstIncomingContactMessage(conv.ID)
	if err != nil {
		return err
	}
	return m.api.updateMessage(ctx, t.ChannelID, t.ThreadTS, m.rootText(conv, preview))
}

func (m *Manager) postMessage(ctx context.Context, msg cmodels.Message) error {
	if msg.Type == cmodels.MessageActivity {
		return nil
	}
	bridged, err := m.store.isBridged(msg.ID)
	if err != nil || bridged {
		return err
	}
	conv, err := m.convs.GetConversation(0, msg.ConversationUUID, "")
	if err != nil {
		return err
	}
	first, err := m.isFirstIncomingContactMessage(conv.ID, msg)
	if err != nil {
		return err
	}
	var rootPreview *cmodels.Message
	if first {
		rootPreview, err = m.firstIncomingContactMessage(conv.ID)
		if err != nil {
			return err
		}
		if rootPreview == nil {
			rootPreview = &msg
		}
	}
	t, hadThread, err := m.ensureThread(ctx, conv, rootPreview)
	if err != nil {
		return err
	}
	if first {
		if hadThread {
			if err := m.api.updateMessage(ctx, t.ChannelID, t.ThreadTS, m.rootText(conv, rootPreview)); err != nil {
				return err
			}
		}
		return m.store.insertRootBridged(t.ChannelID, t.ThreadTS, msg.ID)
	}
	ts, err := m.api.postMessage(ctx, t.ChannelID, t.ThreadTS, m.messageText(msg))
	if err != nil {
		return err
	}
	return m.store.insertOutgoing(t.ChannelID, ts, msg.ID)
}

// rootText is the thread root: who wrote in, their organization, and the conversation's state.
func (m *Manager) rootText(conv cmodels.Conversation, rootPreview *cmodels.Message) string {
	c := conv.Contact
	name := strings.TrimSpace(c.FirstName + " " + c.LastName)
	if name == "" {
		name = "Unknown contact"
	}
	subject := conv.Subject.String
	if subject == "" {
		subject = "(no subject)"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "*#%s %s*\n", escapeMrkdwn(conv.ReferenceNumber), escapeMrkdwn(subject))
	b.WriteString(escapeMrkdwn(name))
	if c.Email.String != "" {
		fmt.Fprintf(&b, " · %s", escapeMrkdwn(c.Email.String))
	}
	if c.OrganizationName.String != "" {
		fmt.Fprintf(&b, " · *%s*", escapeMrkdwn(c.OrganizationName.String))
		if c.OrganizationExternalID.String != "" {
			fmt.Fprintf(&b, " (teamId `%s`)", escapeMrkdwn(c.OrganizationExternalID.String))
		}
	}
	b.WriteString("\n")

	parts := []string{"Channel: " + channelLabel(conv.InboxChannel)}
	if conv.Status.String != "" {
		parts = append(parts, "Status: "+escapeMrkdwn(conv.Status.String))
	}
	assignee := "unassigned"
	if conv.AssignedUserID.Valid {
		if u, err := m.users.GetAgentCachedOrLoad(conv.AssignedUserID.Int); err == nil {
			assignee = u.FullName()
		}
	}
	parts = append(parts, "Assignee: "+escapeMrkdwn(assignee))
	if tags := tagNames(conv.Tags); len(tags) > 0 {
		parts = append(parts, "Tags: "+escapeMrkdwn(strings.Join(tags, ", ")))
	}
	b.WriteString(strings.Join(parts, " · "))

	rootURL := m.appRootURL()
	if rootPreview != nil {
		preview := *rootPreview
		attachments := append(attachment.Attachments(nil), preview.Attachments...)
		m.signAttachmentURLs(attachments)
		preview.Attachments = attachments
		appendRootPreview(&b, preview, rootURL)
	}

	if rootURL != "" {
		fmt.Fprintf(&b, "\n<%s/inboxes/all/conversation/%s|Open in Libredesk>", strings.TrimRight(rootURL, "/"), conv.UUID)
	}
	b.WriteString("\n_Reply in this thread to add a note. Mention the bot to send your reply to the customer._")
	return b.String()
}

func (m *Manager) isFirstIncomingContactMessage(conversationID int, msg cmodels.Message) (bool, error) {
	if msg.Type != cmodels.MessageIncoming || msg.SenderType != cmodels.SenderTypeContact || msg.Private {
		return false, nil
	}
	id, ok, err := m.store.firstIncomingContactMessageID(conversationID)
	if err != nil || !ok {
		return false, err
	}
	return msg.ID == id, nil
}

func (m *Manager) firstIncomingContactMessage(conversationID int) (*cmodels.Message, error) {
	msg, ok, err := m.store.getFirstIncomingContactMessage(conversationID)
	if err != nil || !ok {
		return nil, err
	}
	attachments := append(attachment.Attachments(nil), msg.Attachments...)
	m.signAttachmentURLs(attachments)
	msg.Attachments = attachments
	return &msg, nil
}

func (m *Manager) appRootURL() string {
	root, err := m.settings.GetAppRootURL()
	if err != nil {
		return ""
	}
	return root
}

func (m *Manager) signAttachmentURLs(attachments attachment.Attachments) {
	root := m.appRootURL()
	for i := range attachments {
		if attachments[i].URL != "" {
			if strings.HasPrefix(attachments[i].URL, "/") && root != "" {
				attachments[i].URL = strings.TrimRight(root, "/") + attachments[i].URL
			}
			continue
		}
		if attachments[i].UUID == "" {
			continue
		}
		attachments[i].URL = m.media.GetURL(attachments[i].UUID, attachments[i].ContentType, attachments[i].Name)
		if strings.HasPrefix(attachments[i].URL, "/") && root != "" {
			attachments[i].URL = strings.TrimRight(root, "/") + attachments[i].URL
		}
	}
}

func channelLabel(channel string) string {
	switch channel {
	case "livechat":
		return "chat"
	case "":
		return "unknown"
	}
	return channel
}

func tagNames(tags null.JSON) []string {
	if !tags.Valid {
		return nil
	}
	var names []string
	if err := json.Unmarshal(tags.JSON, &names); err != nil {
		return nil
	}
	return names
}

// messageText is a message as posted into the thread: who wrote it, what kind it is, and its text.
func (m *Manager) messageText(msg cmodels.Message) string {
	author := strings.TrimSpace(msg.Author.FirstName + " " + msg.Author.LastName)
	var header string
	switch {
	case msg.SenderType == cmodels.SenderTypeContact:
		header = ":bust_in_silhouette: *" + escapeMrkdwn(orDefault(author, "Customer")) + "* (customer)"
	case msg.Private:
		header = ":memo: *" + escapeMrkdwn(orDefault(author, "Agent")) + "* (note)"
	default:
		header = ":outbox_tray: *" + escapeMrkdwn(orDefault(author, "Agent")) + "* (sent to customer)"
	}

	var b strings.Builder
	b.WriteString(header)
	text := plainTextFromMessage(msg)
	if q := quote(escapeMrkdwn(text)); q != "" {
		b.WriteString("\n" + q)
	}
	root := m.appRootURL()
	attachments := append(attachment.Attachments(nil), msg.Attachments...)
	m.signAttachmentURLs(attachments)
	appendAttachments(&b, attachments, root)
	return b.String()
}

func orDefault(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// ---- Slack -> Libredesk ----

// slackEvent is the part of a Slack message or app_mention event the bridge reads.
type slackEvent struct {
	Type     string      `json:"type"`
	Subtype  string      `json:"subtype"`
	Channel  string      `json:"channel"`
	User     string      `json:"user"`
	BotID    string      `json:"bot_id"`
	Text     string      `json:"text"`
	TS       string      `json:"ts"`
	ThreadTS string      `json:"thread_ts"`
	Files    []slackFile `json:"files"`
}

type slackFile struct {
	Name               string `json:"name"`
	Mimetype           string `json:"mimetype"`
	Size               int    `json:"size"`
	URLPrivateDownload string `json:"url_private_download"`
}

func (m *Manager) handleSlack(ctx context.Context, ev slackEvent) error {
	if ev.Type != "message" && ev.Type != "app_mention" {
		return nil
	}
	switch ev.Subtype {
	case "", "file_share", "thread_broadcast", "bot_message":
	default:
		return nil
	}
	// Only replies inside a thread of the bridge's channel.
	if ev.Channel != m.cfg.ChannelID || ev.ThreadTS == "" || ev.ThreadTS == ev.TS {
		return nil
	}
	bot, ok := m.allowedBot(ctx, ev)
	if !ok {
		return nil
	}

	t, ok, err := m.store.threadByTS(ev.Channel, ev.ThreadTS)
	if err != nil || !ok {
		return err
	}
	claimID, ok, err := m.store.claim(ev.Channel, ev.TS)
	if err != nil || !ok {
		return err
	}
	// Slack does not retry an event that was answered with 200, and the event is now claimed.
	// Every failure from here on tells the Slack user, so they can send the message again.
	if err := m.addFromSlack(ctx, ev, t, claimID, bot); err != nil {
		if err.userText != "" {
			m.replyInThread(ctx, ev, err.userText)
		}
		return err.err
	}
	return nil
}

// slackBot is an allowlisted Slack bot: its messages are added as the agent with this email.
type slackBot struct {
	email string
}

// allowedBot decides whether an event's author may be handled. A human author gives (nil, true).
// A bot gives its allowlist entry, or false when it is the bridge itself, is not listed, or echoes
// one of the bridge's warnings.
func (m *Manager) allowedBot(ctx context.Context, ev slackEvent) (*slackBot, bool) {
	email, listed := m.allowedBots[ev.BotID]
	if !listed && ev.User != "" {
		email, listed = m.allowedBots[ev.User]
	}
	if ev.BotID == "" && ev.Subtype != "bot_message" && !listed {
		return nil, ev.User != ""
	}
	// Never handle the bridge's own posts, even when its IDs are listed. Without its identity an own
	// post cannot be told apart, so skip instead of risking a loop.
	own := m.ensureBotUserID(ctx)
	if own == "" {
		m.lo.Error("slack bot message skipped: the bridge's own Slack identity is unknown", "bot_id", ev.BotID, "user", ev.User, "ts", ev.TS)
		return nil, false
	}
	if ev.User == own || (m.botID != "" && ev.BotID == m.botID) || !listed {
		return nil, false
	}
	if isBridgeWarning(ev.Text) {
		m.lo.Warn("slack bot message skipped: it repeats a bridge warning", "bot_id", ev.BotID, "user", ev.User, "ts", ev.TS)
		return nil, false
	}
	return &slackBot{email: email}, true
}

// Every warning the bridge posts in a thread (see replyInThread) starts with one of these.
const (
	warnNotAdded = "Not added to Libredesk"
	warnNotSent  = "Not sent to the customer"
)

// isBridgeWarning reports whether text holds a warning the bridge posted, so a bot that quotes or
// echoes the bridge's output cannot feed it back.
func isBridgeWarning(text string) bool {
	return strings.Contains(text, ":warning: "+warnNotAdded) || strings.Contains(text, ":warning: "+warnNotSent)
}

// A bot may send at most botReplyLimit customer replies per thread within botReplyWindowLen.
const (
	botReplyLimit     = 5
	botReplyWindowLen = 10 * time.Minute
)

type botReplyWindow struct {
	sent   []time.Time
	warned bool
}

// botReplyAllowed counts one customer reply by a bot in a thread. Over the limit it returns false;
// warn is true the first time, so the thread gets one warning per burst.
func (m *Manager) botReplyAllowed(threadTS string, now time.Time) (ok, warn bool) {
	for ts, w := range m.botReplies {
		for len(w.sent) > 0 && now.Sub(w.sent[0]) >= botReplyWindowLen {
			w.sent = w.sent[1:]
		}
		if len(w.sent) == 0 {
			delete(m.botReplies, ts)
		}
	}
	w := m.botReplies[threadTS]
	if w == nil {
		w = &botReplyWindow{}
		m.botReplies[threadTS] = w
	}
	if len(w.sent) >= botReplyLimit {
		warn = !w.warned
		w.warned = true
		return false, warn
	}
	w.sent = append(w.sent, now)
	w.warned = false
	return true, false
}

// slackError is a failure to add a Slack message, with the text shown to the Slack user.
type slackError struct {
	userText string
	err      error
}

func failed(userText string, err error) *slackError {
	return &slackError{userText: userText + " Please send it again.", err: err}
}

// addFromSlack adds a claimed Slack message to the conversation as a note or a customer reply.
func (m *Manager) addFromSlack(ctx context.Context, ev slackEvent, t thread, claimID int, bot *slackBot) *slackError {
	agent, email, err := m.agentFor(ctx, ev, bot)
	if err != nil {
		if email != "" {
			return &slackError{userText: fmt.Sprintf("Not added to Libredesk: no enabled Libredesk agent has the email %s.", email), err: err}
		}
		return failed("Not added to Libredesk: the Slack user's email could not be read.", err)
	}

	// Without the bot's own ID a mention cannot be told apart from a note, so stop instead of guessing.
	botID := m.ensureBotUserID(ctx)
	if botID == "" {
		return failed("Not added to Libredesk: the bridge could not identify its Slack bot.", errors.New("slack bot user ID unknown"))
	}
	respond := strings.Contains(ev.Text, "<@"+botID+">")
	if respond && bot != nil {
		if ok, warn := m.botReplyAllowed(ev.ThreadTS, time.Now()); !ok {
			e := &slackError{err: fmt.Errorf("slack bot reply dropped: over %d replies per thread in %s (bot_id %q, user %q)", botReplyLimit, botReplyWindowLen, ev.BotID, ev.User)}
			if warn {
				e.userText = fmt.Sprintf("%s: a bot may send at most %d replies per thread in %d minutes. Bot replies over that are dropped.", warnNotSent, botReplyLimit, int(botReplyWindowLen.Minutes()))
			}
			return e
		}
	}
	content := mrkdwnToHTML(stripMention(ev.Text, botID), func(id string) string {
		if u, err := m.slackUser(ctx, id); err == nil {
			return u.Name
		}
		return ""
	})

	media, err := m.uploadFiles(ctx, ev.Files, agent.ID)
	if err != nil {
		return failed("Not added to Libredesk: a file could not be copied.", err)
	}
	if content == "" && len(media) == 0 {
		return nil
	}

	var msg cmodels.Message
	if respond {
		conv, err := m.convs.GetConversation(0, t.ConversationUUID, "")
		if err != nil {
			return failed("Not sent to the customer: the conversation could not be loaded.", err)
		}
		var to []string
		if conv.InboxChannel == "email" && conv.Contact.Email.String != "" {
			to = []string{conv.Contact.Email.String}
		}
		msg, err = m.convs.QueueReply(media, conv.InboxID, agent.ID, conv.ContactID, conv.UUID, content, to, nil, nil, "", map[string]any{"slack_ts": ev.TS})
		if err != nil {
			return failed("Not sent to the customer: "+err.Error()+".", err)
		}
	} else {
		msg, err = m.convs.SendPrivateNote(media, agent.ID, t.ConversationUUID, content, nil)
		if err != nil {
			return failed("Not added to Libredesk: "+err.Error()+".", err)
		}
	}
	// The message exists in Libredesk; a failure here only risks posting it back to Slack.
	if err := m.store.setMessageID(claimID, msg.ID); err != nil {
		m.lo.Error("recording slack message", "message_id", msg.ID, "error", err)
	}
	reaction := reactionNote
	if respond {
		reaction = reactionReply
	}
	if err := m.api.addReaction(ctx, ev.Channel, ev.TS, reaction); err != nil {
		m.lo.Warn("adding slack reaction", "error", err)
	}
	return nil
}

// agentFor returns the Libredesk agent for a Slack message: the agent with the Slack user's email,
// or the configured agent for an allowlisted Slack bot.
func (m *Manager) agentFor(ctx context.Context, ev slackEvent, bot *slackBot) (umodels.User, string, error) {
	var email string
	if bot != nil {
		email = bot.email
	} else {
		u, err := m.slackUser(ctx, ev.User)
		if err != nil {
			return umodels.User{}, "", err
		}
		email = u.Email
		if alias, ok := m.cfg.AgentEmailAliases[strings.ToLower(email)]; ok {
			email = alias
		}
	}
	if email == "" {
		return umodels.User{}, "", errors.New("slack user has no email")
	}
	agent, err := m.users.GetAgent(0, email)
	if err != nil {
		return umodels.User{}, email, err
	}
	if !agent.Enabled {
		return umodels.User{}, email, fmt.Errorf("agent %d is disabled", agent.ID)
	}
	return agent, email, nil
}

// uploadFiles copies Slack files into Libredesk media, owned by the agent so they link to the agent's message.
func (m *Manager) uploadFiles(ctx context.Context, files []slackFile, agentID int) ([]mmodels.Media, error) {
	var out []mmodels.Media
	for _, f := range files {
		if f.URLPrivateDownload == "" {
			continue
		}
		data, err := m.api.download(ctx, f.URLPrivateDownload)
		if err != nil {
			return nil, err
		}
		id := uuid.New().String()
		_, contentType, err := m.media.Upload(id, f.Mimetype, bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		med, err := m.media.Insert(null.StringFrom(attachment.DispositionAttachment), orDefault(f.Name, "file"), contentType, "", null.String{}, id, null.Int{}, len(data), []byte("{}"), false, null.IntFrom(agentID))
		if err != nil {
			return nil, err
		}
		out = append(out, med)
	}
	return out, nil
}

// replyInThread tells the Slack user why their message did not reach Libredesk.
func (m *Manager) replyInThread(ctx context.Context, ev slackEvent, text string) {
	if _, err := m.api.postMessage(ctx, ev.Channel, ev.ThreadTS, ":warning: "+escapeMrkdwn(text)); err != nil {
		m.lo.Error("posting slack bridge error to thread", "error", err)
	}
}
