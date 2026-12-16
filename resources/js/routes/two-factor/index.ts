import { route } from '@/lib/route';

export const enable = route('/user/two-factor-authentication', 'post');
export const disable = route('/user/two-factor-authentication', 'delete');
export const confirm = route('/user/confirmed-two-factor-authentication', 'post');
export const qrCode = route('/user/two-factor-qr-code');
export const secretKey = route('/user/two-factor-secret-key');
export const recoveryCodes = route('/user/two-factor-recovery-codes');
export const regenerateRecoveryCodes = route('/user/two-factor-recovery-codes', 'post');
