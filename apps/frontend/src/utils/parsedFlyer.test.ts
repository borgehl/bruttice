import { describe, expect, it } from 'vitest';
import type { ParsedEvent } from '../types/parser';
import { knownName, parsedFormValues } from './parsedFlyer';

const event: ParsedEvent = {
  title: 'Show',
  link: '',
  venue: 'The Hall',
  region: '',
  age: '',
  date: '2030-01-10',
  startTime: '19:00',
  doorsTime: '',
  coverCost: '',
  tags: ['music'],
  notes: [],
};

describe('parsedFormValues', () => {
  it('leaves out what the parser did not give', () => {
    const values = parsedFormValues(event);
    expect(values).toMatchObject({ title: 'Show', venue: 'The Hall', date: '2030-01-10', tags: ['music'] });
    expect(values).not.toHaveProperty('link');
    expect(values).not.toHaveProperty('region');
    expect(values).not.toHaveProperty('age');
  });
});

describe('knownName', () => {
  it('finds a name whatever its case', () => {
    expect(knownName('the hall', ['The Hall'])).toBe('The Hall');
  });

  it('is empty for a name the site does not have', () => {
    expect(knownName('Elsewhere', ['The Hall'])).toBe('');
  });
});
