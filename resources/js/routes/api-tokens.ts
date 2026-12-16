import { route } from '@/lib/route';

export const index = route('/settings/api-tokens');
export const store = route('/settings/api-tokens', 'post');
export const destroy = route('/settings/api-tokens/{id}', 'delete');
