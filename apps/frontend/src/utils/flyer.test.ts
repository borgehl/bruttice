import { describe, expect, it } from 'vitest'
import { fitWithin } from './flyer'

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
