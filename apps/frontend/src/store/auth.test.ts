import { beforeEach, describe, expect, it, vi } from 'vitest'
import { checkAdminSession } from '../services/api'
import { useAuthStore } from './auth'

vi.mock('../services/api', () => ({
  adminLogin: vi.fn(),
  adminLogout: vi.fn(),
  checkAdminSession: vi.fn(),
}))

describe('checkSession', () => {
  beforeEach(() => {
    useAuthStore.setState({ isAuthenticated: false, isLoading: false, sessionChecked: false })
  })

  it('does not count the session as checked until the server answers', async () => {
    let answer: (value: { success: boolean }) => void = () => {}
    vi.mocked(checkAdminSession).mockReturnValue(new Promise((resolve) => (answer = resolve)))

    const check = useAuthStore.getState().checkSession()
    expect(useAuthStore.getState().sessionChecked).toBe(false)

    answer({ success: true })
    await check
    expect(useAuthStore.getState()).toMatchObject({ sessionChecked: true, isAuthenticated: true, isLoading: false })
  })

  it('counts a failed check, so the page can send you to the login', async () => {
    vi.mocked(checkAdminSession).mockRejectedValue(new Error('offline'))
    await useAuthStore.getState().checkSession()
    expect(useAuthStore.getState()).toMatchObject({ sessionChecked: true, isAuthenticated: false })
  })
})
