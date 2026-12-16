import { describe, expect, it } from 'vitest'
import { hasDraft, nextEventForm, type AddEventFormData } from './eventForm'

const sent: AddEventFormData = {
  title: 'Broth',
  link: 'example.com',
  venue: 'The Hall',
  region: 'tulsa',
  age: '21+',
  date: '2030-01-10',
  startTime: '21:00',
  doorsTime: '20:00',
  coverCost: '5.00',
  tags: ['music'],
}

describe('nextEventForm', () => {
  it('keeps what events share and clears the rest', () => {
    expect(nextEventForm(sent)).toEqual({
      title: '',
      link: 'example.com',
      venue: 'The Hall',
      region: 'tulsa',
      age: '21+',
      date: '',
      startTime: '',
      doorsTime: '',
      coverCost: '',
      tags: ['music'],
    })
  })
})

describe('hasDraft', () => {
  it('is false for a form holding only what carries over', () => {
    expect(hasDraft(nextEventForm(sent))).toBe(false)
  })

  it('is true once something of this event is typed', () => {
    expect(hasDraft({ ...nextEventForm(sent), title: 'K' })).toBe(true)
    expect(hasDraft({ ...nextEventForm(sent), date: '2030-01-11' })).toBe(true)
  })
})
