import { useState, useEffect, useRef, type ChangeEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAdminSession } from '../hooks/useAdminSession';
import { useFlyerViewerStore } from '../store/flyerViewer';
import { adminAddEvent, uploadFlyer } from '../services/api';
import AdminSubHeader from '../components/features/AdminSubHeader';
import AddEventForm, { type AddEventFormData } from '../components/features/AddEventForm';
import Page from '../components/ui/Page';
import LoadingBlock from '../components/ui/LoadingBlock';
import InlineError from '../components/ui/InlineError';
import Button from '../components/ui/Button';
import { buttonClass } from '../components/ui/Button/buttonClass';
import { shrinkFlyer } from '../utils/flyer';
import { readImage } from '../utils/sponsor';

interface Flyer {
  image: Blob;
  // an address of the picture in this browser, to show it before it is uploaded
  preview: string;
}

// Adding events by reading them off a flyer: the picture stays beside the form while the events
// are typed in one after another, and each one gets the picture as its flyer.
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
  // where the flyer is stored, once the first event needed it
  const storedUrl = useRef<string | null>(null);
  const formPane = useRef<HTMLDivElement>(null);

  const preview = flyer?.preview;
  useEffect(() => {
    if (!preview) return;
    return () => URL.revokeObjectURL(preview);
  }, [preview]);

  const handleFile = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setReading(true);
    setError(null);
    try {
      const image = await shrinkFlyer(file);
      storedUrl.current = null;
      setAdded({ count: 0, last: '' });
      setFlyer({ image, preview: URL.createObjectURL(image) });
    } catch (err) {
      setError(err instanceof Error ? err.message : "That file can't be read as a picture.");
    } finally {
      setReading(false);
    }
  };

  const handleReplace = () => {
    if (draft && !window.confirm('The event you started has not been added. Discard it?')) return;
    setDraft(false);
    setFlyer(null);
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
      formPane.current?.scrollTo({ top: 0 });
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
        <Button size="sm" onClick={handleReplace} disabled={saving} className="shrink-0">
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
          </p>
          <AddEventForm key={flyer.preview} isAdmin keepOnSubmit onDraftChange={setDraft} onSubmit={handleSubmit} />
        </div>
      </div>
    </Page>
  );
}
