import { describe, expect, it } from 'vitest'
import { fitWithin, imageForParser, MAX_FLYER_BYTES } from './flyer'

describe('imageForParser', () => {
  const picture = (type: string, size = 10) => new Blob([new Uint8Array(size)], { type })
  const shrunk = picture('image/jpeg')

  it('sends a JPEG or PNG that fits as it is', () => {
    for (const type of ['image/jpeg', 'image/png']) {
      const original = picture(type, MAX_FLYER_BYTES)
      expect(imageForParser(original, shrunk)).toBe(original)
    }
  })

  it('sends the redrawn picture for a larger file or another type', () => {
    expect(imageForParser(picture('image/jpeg', MAX_FLYER_BYTES + 1), shrunk)).toBe(shrunk)
    expect(imageForParser(picture('image/webp'), shrunk)).toBe(shrunk)
  })
})

describe('fitWithin', () => {
  it('scales the longest side down', () => {
    expect(fitWithin(3200, 4000, 1600)).toEqual({ width: 1280, height: 1600 })
    expect(fitWithin(4000, 3000, 1600)).toEqual({ width: 1600, height: 1200 })
  })

  it('never scales up', () => {
    expect(fitWithin(1216, 1504, 1600)).toEqual({ width: 1216, height: 1504 })
  })

  it('keeps a very thin picture at least a pixel wide', () => {
    expect(fitWithin(1, 10000, 1600)).toEqual({ width: 1, height: 1600 })
  })
})
