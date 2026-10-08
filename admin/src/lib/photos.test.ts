import { describe, expect, it } from 'vitest'
import { movePhoto } from './photos'

describe('movePhoto', () => {
  it('schimbă poziția cu vecinul (prima = copertă)', () => {
    expect(movePhoto([1, 2, 3], 1, -1)).toEqual([2, 1, 3])
    expect(movePhoto([1, 2, 3], 1, 1)).toEqual([1, 3, 2])
  })
  it('ignoră mutările în afara listei', () => {
    expect(movePhoto([1, 2, 3], 0, -1)).toBeNull()
    expect(movePhoto([1, 2, 3], 2, 1)).toBeNull()
    expect(movePhoto([], 0, 1)).toBeNull()
  })
})
