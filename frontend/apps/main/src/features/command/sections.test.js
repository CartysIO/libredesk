import { describe, expect, it } from 'vitest'
import { SECTIONS, SECTION_LABEL_KEYS, SECTION_ORDER } from './sections'

describe('palette sections', () => {
  it('lists every section once', () => {
    expect([...SECTION_ORDER].sort()).toEqual(Object.values(SECTIONS).sort())
  })

  it('shows Go to before the long Create group', () => {
    expect(SECTION_ORDER.indexOf(SECTIONS.GOTO)).toBeLessThan(
      SECTION_ORDER.indexOf(SECTIONS.CREATE)
    )
  })

  it('has a label key for every section', () => {
    for (const section of SECTION_ORDER) expect(SECTION_LABEL_KEYS[section]).toBeTruthy()
  })
})
