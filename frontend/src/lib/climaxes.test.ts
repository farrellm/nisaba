import { describe, expect, it } from 'vitest'
import { climaxOptions, climaxesOrDefault } from './climaxes'

describe('climaxes', () => {
  it('lists 1 to max', () => {
    expect(climaxOptions(3)).toEqual(['1', '2', '3'])
  })

  it('keeps supported counts and defaults the rest to 1', () => {
    expect(climaxesOrDefault('2', 3)).toBe('2')
    for (const bad of [undefined, '', '0', '4', 'two']) {
      expect(climaxesOrDefault(bad, 3)).toBe('1')
    }
  })
})
