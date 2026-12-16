import type { ParsedEvent } from '../types/parser';
import type { AddEventFormData } from './eventForm';

// The form's starting values for a parsed event. A field the parser didn't give is left out, so the
// form keeps its default.
export function parsedFormValues(event: ParsedEvent): Partial<AddEventFormData> {
  const values: Partial<AddEventFormData> = {
    title: event.title,
    date: event.date,
    startTime: event.startTime,
    doorsTime: event.doorsTime,
    coverCost: event.coverCost,
    tags: event.tags,
  };
  if (event.link) values.link = event.link;
  if (event.venue) values.venue = event.venue;
  if (event.region) values.region = event.region;
  if (event.age) values.age = event.age;
  return values;
}

// The site's own spelling of a name, or '' if the site doesn't have it.
export function knownName(name: string, known: string[]): string {
  return known.find((candidate) => candidate.toLowerCase() === name.toLowerCase()) ?? '';
}
