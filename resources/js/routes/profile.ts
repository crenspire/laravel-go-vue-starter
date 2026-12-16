import { route } from '@/lib/route';

export const edit = route('/settings/profile');
export const update = route('/settings/profile', 'patch');
export const destroy = route('/settings/profile', 'delete');
export const updateAvatar = route('/settings/avatar', 'post');
export const destroyAvatar = route('/settings/avatar', 'delete');
