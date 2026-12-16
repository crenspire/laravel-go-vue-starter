import { route } from '@/lib/route';

export const request = route('/forgot-password');
export const email = route('/forgot-password', 'post');
export const reset = route('/reset-password/{token}');
export const update = route('/reset-password', 'post');
