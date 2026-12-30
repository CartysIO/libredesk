import { describe, test, expect } from 'vitest'
import { isValidAssetUrl } from './assetUrl'

describe('isValidAssetUrl', () => {
  test('accepts empty, https, and root-relative paths', () => {
    expect(isValidAssetUrl('')).toBe(true)
    expect(isValidAssetUrl('https://cdn.example.com/logo.png')).toBe(true)
    expect(isValidAssetUrl('/static/public/clyr-inbox-logo.png')).toBe(true)
  })

  test('rejects protocol-relative and javascript URLs', () => {
    expect(isValidAssetUrl('//cdn.example.com/logo.png')).toBe(false)
    expect(isValidAssetUrl('javascript:alert(1)')).toBe(false)
  })
})