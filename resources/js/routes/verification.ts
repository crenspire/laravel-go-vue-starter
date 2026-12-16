import { route } from '@/lib/route';

export const notice = route('/verify-email');
export const send = route('/verify-email', 'post');
