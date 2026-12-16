// A kind of flyer the parser service can read.
export interface Parser {
  id: string;
  name: string;
}

// One event read off a flyer. A field the parser didn't give is empty.
export interface ParsedEvent {
  title: string;
  link: string;
  venue: string;
  region: string;
  age: string;
  date: string;
  startTime: string;
  doorsTime: string;
  coverCost: string;
  tags: string[];
  // what to check before adding the event
  notes: string[];
}

export interface ParsedFlyer {
  events: ParsedEvent[];
  // things that were read but could not be turned into events
  problems: string[];
}
