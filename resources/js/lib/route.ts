// A small replacement for Laravel Wayfinder's generated route functions. Each route is a function
// that returns `{ url, method }` (what `<Link href>` and `useHttp().submit` accept), with `.url()`
// for the bare URL and `.form()` for the props of Inertia's `<Form>`.

export type Method = 'get' | 'post' | 'put' | 'patch' | 'delete';

export type RouteDefinition<M extends Method = Method> = {
    url: string;
    method: M;
};

export type RouteOptions = {
    query?: Record<string, string | number | boolean | null | undefined>;
};

export type RouteParams = Record<string, string | number> | string | number;

function withQuery(url: string, options?: RouteOptions): string {
    const entries = Object.entries(options?.query ?? {}).filter(
        ([, value]) => value !== undefined && value !== null && value !== '',
    );
    if (entries.length === 0) {
        return url;
    }
    const search = new URLSearchParams(entries.map(([key, value]) => [key, String(value)]));

    return `${url}?${search.toString()}`;
}

function fill(path: string, params?: RouteParams): string {
    if (params === undefined) {
        return path;
    }
    if (typeof params !== 'object') {
        return path.replace(/\{[^}]+\}/, encodeURIComponent(String(params)));
    }

    return path.replace(/\{([^}]+)\}/g, (_, key: string) => encodeURIComponent(String(params[key] ?? '')));
}

export type Route<M extends Method> = ((params?: RouteParams, options?: RouteOptions) => RouteDefinition<M>) & {
    url: (params?: RouteParams, options?: RouteOptions) => string;
    form: (params?: RouteParams, options?: RouteOptions) => { action: string; method: M };
    definition: RouteDefinition<M>;
};

export function route<M extends Method = 'get'>(path: string, method?: M): Route<M> {
    const verb = (method ?? 'get') as M;
    const url = (params?: RouteParams, options?: RouteOptions) => withQuery(fill(path, params), options);
    const fn = ((params?: RouteParams, options?: RouteOptions) => ({
        url: url(params, options),
        method: verb,
    })) as Route<M>;
    fn.url = url;
    fn.form = (params?: RouteParams, options?: RouteOptions) => ({ action: url(params, options), method: verb });
    fn.definition = { url: path, method: verb };

    return fn;
}
