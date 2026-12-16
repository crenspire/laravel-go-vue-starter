import { route } from '@/lib/route';

export const home = route('/');
export const dashboard = route('/dashboard');
export const login = route('/login');
export const register = route('/register');
export const logout = route('/logout', 'post');
export const leaveImpersonation = route('/impersonate', 'delete');
