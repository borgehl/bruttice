export interface AddEventFormData {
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
  email?: string;
}

// The form for the next event of the same flyer: what the events usually share is kept, what
// sets them apart is cleared.
export function nextEventForm(sent: AddEventFormData): AddEventFormData {
  return { ...sent, title: '', date: '', startTime: '', doorsTime: '', coverCost: '' };
}

// Whether something was typed that would be lost with the form.
export function hasDraft(form: AddEventFormData): boolean {
  return [form.title, form.date, form.startTime, form.doorsTime, form.coverCost].some((value) => value !== '');
}
