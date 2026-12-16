import { useState, useEffect } from 'react';
import { useSearchParams, Link } from 'react-router-dom';
import { verifyEvent } from '../services/api';
import Page from '../components/ui/Page';
import LoadingBlock from '../components/ui/LoadingBlock';
import StatusScreen from '../components/ui/StatusScreen';
import { buttonClass } from '../components/ui/Button/buttonClass';

export default function VerifyEventPage() {
  const [searchParams] = useSearchParams();
  const verifyKey = searchParams.get('verifyKey');

  const [loading, setLoading] = useState(true);
  const [success, setSuccess] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function verify() {
      if (!verifyKey) {
        setError('No verification key provided');
        setLoading(false);
        return;
      }

      try {
        await verifyEvent(verifyKey);
        setSuccess(true);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to verify event');
      } finally {
        setLoading(false);
      }
    }

    verify();
  }, [verifyKey]);

  const toCalendar = (
    <Link to="/" className={buttonClass({ variant: 'primary', size: 'lg', full: true })}>
      Go to calendar
    </Link>
  );

  if (loading) {
    return (
      <Page title="Verify">
        <LoadingBlock label="Verifying your email" />
      </Page>
    );
  }

  if (error) {
    return (
      <Page title="Verify">
        <StatusScreen kind="error" title="Verification failed" action={toCalendar}>
          This link is invalid or has expired. Submit the event again to get a new one.
        </StatusScreen>
      </Page>
    );
  }

  if (success) {
    return (
      <Page title="Verify">
        <StatusScreen kind="success" title="Email verified" action={toCalendar}>
          Thanks for verifying your email. Your event will be reviewed by an admin soon.
        </StatusScreen>
      </Page>
    );
  }

  return null;
}
