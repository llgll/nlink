import { createRouter, createWebHistory } from "vue-router";
import { useAuthStore } from "../stores/auth";

const routes = [
  {
    path: "/login",
    name: "Login",
    component: () => import("../views/LoginView.vue"),
    meta: { requiresAuth: false },
  },
  {
    path: "/",
    name: "Layout",
    component: () => import("../views/MainLayout.vue"),
    meta: { requiresAuth: true },
    children: [
      {
        path: "",
        redirect: "/devices",
      },
      {
        path: "devices",
        name: "Devices",
        component: () => import("../views/DeviceList.vue"),
      },
      {
        path: "mesh",
        name: "Mesh",
        component: () => import("../views/MeshNetwork.vue"),
      },
      {
        path: "forwarding",
        name: "Forwarding",
        component: () => import("../views/PortForward.vue"),
      },
      {
        path: "forwarding/:deviceCode",
        name: "DeviceForwarding",
        component: () => import("../views/PortForward.vue"),
        props: true,
      },
      {
        path: "profile",
        name: "Profile",
        component: () => import("../views/Profile.vue"),
      },
    ],
  },
  {
    path: "/:pathMatch(.*)*",
    redirect: "/",
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

// 全局前置守卫
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore();
  const requiresAuth = to.matched.some(
    (record) => record.meta.requiresAuth !== false,
  );

  if (requiresAuth && !authStore.isLoggedIn) {
    next({ name: "Login" });
  } else if (to.name === "Login" && authStore.isLoggedIn) {
    next({ name: "Devices" });
  } else {
    next();
  }
});

export default router;
