import { Layout } from '@/routers/constant';

const nodeRouter = {
    sort: 15,
    path: '/nodes',
    name: 'Node-Menu',
    component: Layout,
    meta: {
        title: 'menu.node',
        icon: 'p-host',
        adminOnly: true,
    },
    children: [
        {
            path: '/nodes',
            name: 'NodeManage',
            component: () => import('@/views/node/index.vue'),
            meta: {
                icon: 'p-host',
                title: 'menu.node',
                adminOnly: true,
            },
        },
    ],
};

export default nodeRouter;
