import { route } from '@/lib/route';

export const dashboard = route('/admin');

export const users = {
    index: route('/admin/users'),
    create: route('/admin/users/create'),
    store: route('/admin/users', 'post'),
    edit: route('/admin/users/{id}/edit'),
    update: route('/admin/users/{id}', 'put'),
    destroy: route('/admin/users/{id}', 'delete'),
    impersonate: route('/admin/users/{id}/impersonate', 'post'),
};

export const roles = {
    index: route('/admin/roles'),
    create: route('/admin/roles/create'),
    store: route('/admin/roles', 'post'),
    edit: route('/admin/roles/{id}/edit'),
    update: route('/admin/roles/{id}', 'put'),
    destroy: route('/admin/roles/{id}', 'delete'),
};

export const permissions = {
    index: route('/admin/permissions'),
    store: route('/admin/permissions', 'post'),
    destroy: route('/admin/permissions/{id}', 'delete'),
};

export const activity = { index: route('/admin/activity') };

export const settings = {
    edit: route('/admin/settings'),
    update: route('/admin/settings', 'put'),
};

export const backups = {
    index: route('/admin/backups'),
    store: route('/admin/backups', 'post'),
};

export const insight = route('/insight');
