import { useState, useEffect, useRef, type ChangeEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAdminSession } from '../hooks/useAdminSession';
import { useFlyerViewerStore } from '../store/flyerViewer';
import { adminAddEvent, fetchParsers, parseFlyer, uploadFlyer } from '../services/api';
import AdminSubHeader from '../components/features/AdminSubHeader';
import AddEventForm, { type AddEventFormData } from '../components/features/AddEventForm';
import Page from '../components/ui/Page';
import LoadingBlock from '../components/ui/LoadingBlock';
import InlineError from '../components/ui/InlineError';
import Button from '../components/ui/Button';
import { buttonClass } from '../components/ui/Button/buttonClass';
import { fieldClass } from '../components/ui/Field';
import { imageForParser, shrinkFlyer } from '../utils/flyer';
import { readImage } from '../utils/image';
import { parsedFormValues } from '../utils/parsedFlyer';
import type { ParsedFlyer, Parser } from '../types/parser';

interface Flyer {
  image: Blob;
  // an address of the picture in this browser, to show it before it is uploaded
  preview: string;
}

const NOTHING_PARSED: ParsedFlyer = { events: [], problems: [] };

// Adding events off a flyer: the picture stays beside the form while the events are added one
// after another, and each one gets the picture as its flyer. The events are typed in by hand, or a
// parser reads them first and the admin checks each one.
export default function AdminFlyerPage() {
  const { isLoading: authLoading } = useAdminSession();
  const openViewer = useFlyerViewerStore((state) => state.open);
  const navigate = useNavigate();

  const [flyer, setFlyer] = useState<Flyer | null>(null);
  const [reading, setReading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [draft, setDraft] = useState(false);
  const [added, setAdded] = useState<{ count: number; last: string }>({ count: 0, last: '' });
  // none unless the site has a parser service
  const [parsers, setParsers] = useState<Parser[]>([]);
  // '' to type the events in by hand
  const [parserId, setParserId] = useState('');
  const [parsing, setParsing] = useState(false);
  const [parsed, setParsed] = useState<ParsedFlyer>(NOTHING_PARSED);
  // the parsed event in the form, past the last one once all were added or skipped
  const [index, setIndex] = useState(0);
  // where the flyer is stored, once the first event needed it
  const storedUrl = useRef<string | null>(null);
  const formPane = useRef<HTMLDivElement>(null);

  const preview = flyer?.preview;
  useEffect(() => {
    if (!preview) return;
    return () => URL.revokeObjectURL(preview);
  }, [preview]);

  useEffect(() => {
    if (authLoading) return;
    // without the list the events can still be typed in
    fetchParsers().then(setParsers, (err) => setError(err instanceof Error ? err.message : 'Failed to fetch the parsers'));
  }, [authLoading]);

  const parse = async (image: Blob) => {
    setParsing(true);
    try {
      const result = await parseFlyer(parserId, await readImage(image));
      setParsed(result);
      if (result.events.length === 0) setError('No events were read from this flyer. Add them by hand.');
    } catch (err) {
      if (err instanceof Error && err.message === 'Authentication required') {
        navigate('/admin/login');
        return;
      }
      const reason = err instanceof Error ? err.message : 'The flyer could not be read';
      setError(`${reason}. Add the events by hand.`);
    } finally {
      setParsing(false);
    }
  };

  const handleFile = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setReading(true);
    setError(null);
    try {
      const image = await shrinkFlyer(file);
      storedUrl.current = null;
      setAdded({ count: 0, last: '' });
      setParsed(NOTHING_PARSED);
      setIndex(0);
      setFlyer({ image, preview: URL.createObjectURL(image) });
      if (parserId) void parse(imageForParser(file, image));
    } catch (err) {
      setError(err instanceof Error ? err.message : "That file can't be read as a picture.");
    } finally {
      setReading(false);
    }
  };

  const current = parsed.events.at(index);
  const left = parsed.events.length - index;

  const handleReplace = () => {
    // a parsed event fills the form, so the count of those left says more than the form does
    const question = left > 0 ? `${left} of the events read from this flyer were not added. Discard them?` : 'The event you started has not been added. Discard it?';
    if ((left > 0 || draft) && !window.confirm(question)) return;
    setDraft(false);
    setError(null);
    setFlyer(null);
  };

  const showNext = () => {
    setIndex((i) => i + 1);
    setDraft(false);
    formPane.current?.scrollTo({ top: 0 });
  };

  const handleSubmit = async (data: AddEventFormData) => {
    if (!flyer) return;
    setSaving(true);
    try {
      storedUrl.current ??= (await uploadFlyer(await readImage(flyer.image))).url;
      await adminAddEvent({
        title: data.title,
        link: data.link,
        venue: data.venue,
        region: data.region,
        age: data.age,
        date: data.date,
        startTime: data.startTime,
        doorsTime: data.doorsTime,
        coverCost: data.coverCost,
        tags: data.tags,
        flyerUrl: storedUrl.current,
      });
      setAdded((prev) => ({ count: prev.count + 1, last: data.title }));
      if (current) showNext();
      else formPane.current?.scrollTo({ top: 0 });
    } catch (err) {
      if (err instanceof Error && err.message === 'Authentication required') {
        navigate('/admin/login');
        return;
      }
      throw err;
    } finally {
      setSaving(false);
    }
  };

  const subheader = <AdminSubHeader current="/admin/add-from-flyer" />;

  if (authLoading) {
    return (
      <Page title="Add from flyer">
        <LoadingBlock label="Checking your session" />
      </Page>
    );
  }

  if (!flyer) {
    return (
      <Page title="Add from flyer" subtitle="Upload a flyer, then add its events while you read it." subheader={subheader}>
        {error && <InlineError message={error} className="mb-5" />}
        {parsers.length > 0 && (
          <div className="mb-5">
            <label htmlFor="parser" className="mb-1.5 block text-[13px] font-medium text-text-muted">
              Read with
            </label>
            <select id="parser" value={parserId} onChange={(e) => setParserId(e.target.value)} className={fieldClass}>
              <option value="">Nothing, I&apos;ll type the events in</option>
              {parsers.map((parser) => (
                <option key={parser.id} value={parser.id}>
                  {parser.name}
                </option>
              ))}
            </select>
          </div>
        )}
        {/* the browser's own file button can't be themed, so the input is hidden and its label is the button */}
        <label
          htmlFor="flyer"
          className={`${buttonClass({ variant: 'outline', size: 'lg', full: true })} has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-accent has-disabled:cursor-not-allowed has-disabled:opacity-50`}
        >
          Choose flyer image
          <input type="file" id="flyer" accept="image/*" onChange={handleFile} disabled={reading} className="sr-only" />
        </label>
        {reading && <LoadingBlock label="Reading the picture" />}
      </Page>
    );
  }

  return (
    <Page
      title="Add from flyer"
      subheader={subheader}
      flush
      action={
        <Button size="sm" onClick={handleReplace} disabled={saving || parsing} className="shrink-0">
          Upload another flyer
        </Button>
      }
    >
      {/* the flyer and the form scroll apart, so the flyer stays in view: above on a phone, to the left from tablet size */}
      <div className="flex h-full flex-col md:flex-row">
        <div className="h-2/5 shrink-0 overflow-y-auto border-b border-border md:h-full md:w-1/2 md:border-b-0 md:border-r">
          <button
            type="button"
            onClick={() => openViewer(flyer.preview, 'these events')}
            aria-label="View the flyer full screen"
            className="block w-full cursor-zoom-in border-0 bg-transparent p-0"
          >
            <img src={flyer.preview} alt="Uploaded flyer" className="block w-full" />
          </button>
        </div>
        <div ref={formPane} className="min-h-0 flex-1 overflow-y-auto px-4 py-4">
          <p role="status" className="text-sm text-text-muted">
            {added.count > 0 && (
              <span className="mb-4 block">
                Added “{added.last}”. {added.count} {added.count === 1 ? 'event' : 'events'} from this flyer.
              </span>
            )}
            {parsed.events.length > 0 && (
              <span className="mb-4 block">
                {current
                  ? `Event ${index + 1} of ${parsed.events.length} read from the flyer. Check it against the picture.`
                  : 'That was the last event read from the flyer.'}
              </span>
            )}
          </p>
          {error && <InlineError message={error} className="mb-5" />}
          {parsed.problems.length > 0 && (
            <div className="mb-4 text-sm text-text-muted">
              <p className="font-medium text-danger">Not turned into events:</p>
              <ul className="list-disc pl-5">
                {parsed.problems.map((problem, i) => (
                  <li key={i}>{problem}</li>
                ))}
              </ul>
            </div>
          )}
          {parsing ? (
            <LoadingBlock label="Reading the events off the flyer" />
          ) : (
            <>
              {current && (
                <div className="mb-4 flex items-start gap-3">
                  <ul className="flex-1 list-disc pl-5 text-sm text-danger">
                    {current.notes.map((note, i) => (
                      <li key={i}>{note}</li>
                    ))}
                  </ul>
                  <Button size="sm" onClick={showNext} disabled={saving} className="shrink-0">
                    Skip this event
                  </Button>
                </div>
              )}
              {/* a new key fills the form with the next parsed event */}
              <AddEventForm
                key={`${flyer.preview}-${parsed.events.length > 0 ? index : 'hand'}`}
                isAdmin
                keepOnSubmit
                initialValues={current ? parsedFormValues(current) : undefined}
                onDraftChange={setDraft}
                onSubmit={handleSubmit}
              />
            </>
          )}
        </div>
      </div>
    </Page>
  );
}
