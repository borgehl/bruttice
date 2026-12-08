import { useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '../store/auth';

// For a page only admins see: checks the session and sends anyone without one to the login page.
// isLoading is true until the server has answered, so a reload is not taken for being signed out.
export function useAdminSession(): { isAuthenticated: boolean; isLoading: boolean } {
  const { isAuthenticated, isLoading, sessionChecked, checkSession } = useAuthStore();
  const navigate = useNavigate();
  const checking = isLoading || !sessionChecked;

  useEffect(() => {
    checkSession();
  }, [checkSession]);

  useEffect(() => {
    if (!checking && !isAuthenticated) {
      navigate('/admin/login');
    }
  }, [checking, isAuthenticated, navigate]);

  return { isAuthenticated, isLoading: checking };
}
