import { createRouter, createWebHistory } from "vue-router";

import { getToken } from "@/api/token";
import AppLayout from "@/layouts/AppLayout.vue";
import LoginView from "@/views/LoginView.vue";
import OverviewView from "@/views/OverviewView.vue";
import TodoView from "@/views/TodoView.vue";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/login",
      name: "login",
      component: LoginView,
      meta: { public: true },
    },
    {
      path: "/",
      component: AppLayout,
      children: [
        { path: "", redirect: "/overview" },
        { path: "overview", name: "overview", component: OverviewView },
        { path: "todos", name: "todos", component: TodoView },
      ],
    },
  ],
});

router.beforeEach((to) => {
  const loggedIn = Boolean(getToken());
  if (!to.meta.public && !loggedIn) {
    return { path: "/login" };
  }
  if (to.path === "/login" && loggedIn) {
    return { path: "/overview" };
  }
  return true;
});

export default router;
