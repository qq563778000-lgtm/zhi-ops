import { Layout } from '@/routers/constant';

const ecosystemRouter = {
    sort: 2.5,
    path: '/ecosystem',
    name: 'Ecosystem-Menu',
    component: Layout,
    meta: {
        icon: 'p-appstore1',
        title: 'menu.ecosystem',
        permission: 'container_view',
    },
    children: [
        {
            path: '/ecosystem',
            name: 'Ecosystem',
            component: () => import('@/views/ecosystem/index.vue'),
            meta: {
                icon: 'p-appstore1',
                title: 'menu.ecosystem',
                permission: 'container_view',
            },
        },
    ],
};

export default ecosystemRouter;
