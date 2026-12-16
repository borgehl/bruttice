import type { LoadError } from '../../../utils/loadError';
import StatusScreen from '../StatusScreen';
import Button from '../Button';

interface LoadFailedProps {
  error: LoadError;
  onRetry: () => void;
}

// A view that could not be loaded at all: what happened, and a way to try again.
export default function LoadFailed({ error, onRetry }: LoadFailedProps) {
  return (
    <StatusScreen
      kind="error"
      title={error.title}
      action={
        <Button variant="primary" size="lg" full onClick={onRetry}>
          Try again
        </Button>
      }
    >
      {error.message}
    </StatusScreen>
  );
}
