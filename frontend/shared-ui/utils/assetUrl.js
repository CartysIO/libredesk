// Mirrors httputil.IsValidAssetURL on the backend.
export const assetUrlRe = /^(?:https?:\/\/[^"'()\s\\<>;{}]+|\/(?!\/)[^"'()\s\\<>;{}]*)$/

export function isValidAssetUrl(value) {
  return !value || (assetUrlRe.test(value) && !value.startsWith('//'))
}