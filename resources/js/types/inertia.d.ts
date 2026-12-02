import type { User } from './auth';

// The props the `share` function in bootstrap/app.go sends with every page...
declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            auth: { user: User | null };
            sidebarOpen: boolean;
            queryMethod: boolean;
            status: string | null;
            demoResetAt: string | null;
        };
    }
}
