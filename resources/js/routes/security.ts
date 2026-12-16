import { route } from '@/lib/route';

export const edit = route('/settings/security');
export const update = route('/settings/password', 'put');
export const logoutOtherDevices = route('/settings/other-devices', 'post');
