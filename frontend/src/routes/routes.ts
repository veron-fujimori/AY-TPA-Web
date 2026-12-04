import type { ComponentType } from "svelte";

import LandingPage from "@/pages/landing/LandingPage.svelte";
import LoginPage from "@/pages/login/LoginPage.svelte";
import RegisterPage1 from "@/pages/register/RegisterPage1.svelte";
import RegisterPage2 from "@/pages/register/RegisterPage2.svelte";
import GoogleCompleteProfilePage from "@/pages/register/GoogleCompleteProfilePage.svelte";
import ForgotPasswordPage from "@/pages/login/ForgotPasswordPage.svelte";
import HomePage from "@/pages/home/HomePage.svelte";
import PremiumPage from "@/pages/premium/PremiumPage.svelte";
import BookmarkPage from "@/pages/bookmark/BookmarkPage.svelte";
import ProfilePage from "@/pages/profile/ProfilePage.svelte";
import ChatPage from "@/pages/chat/ChatPage.svelte";
import CommunityPage from "@/pages/community/CommunityPage.svelte";
import CommunityDetailPage from "@/pages/community/CommunityDetailPage.svelte";
import ThreadDetailPage from "@/components/home/main-side/ThreadDetailPage.svelte";
import ExplorePage from "@/pages/explore/ExplorePage.svelte";
import NotificationPage from "@/pages/notification/NotificationPage.svelte";
import NotFoundPage from "@/pages/shared/NotFoundPage.svelte";
import AdminLoginPage from "@/pages/admin/AdminLoginPage.svelte";
import AdminDashboard from "@/pages/admin/AdminDashboard.svelte";
import SettingsPage from "@/pages/settings/SettingsPage.svelte";

export interface RouteConfig {
  path: string;
  component: ComponentType;
  requiresAuth?: boolean;
  guestOnly?: boolean;
  requiresAdmin?: boolean;
}

const routes: RouteConfig[] = [
  { path: "/", component: LandingPage, guestOnly: true },
  { path: "/login", component: LoginPage, guestOnly: true },
  { path: "/register", component: RegisterPage1, guestOnly: true },
  { path: "/register/verify", component: RegisterPage2, guestOnly: true },
  { path: "/forgot-password", component: ForgotPasswordPage, guestOnly: true },
  { path: "/complete-profile", component: GoogleCompleteProfilePage },
  { path: "/home", component: HomePage, requiresAuth: true },
  { path: "/premium", component: PremiumPage, requiresAuth: true },
  { path: "/explore", component: ExplorePage, requiresAuth: true },
  { path: "/notifications", component: NotificationPage, requiresAuth: true },
  { path: "/bookmarks", component: BookmarkPage, requiresAuth: true },
  { path: "/profile/:username", component: ProfilePage, requiresAuth: true },
  { path: "/community", component: CommunityPage, requiresAuth: true },
  {
    path: "/community/:communityId",
    component: CommunityDetailPage,
    requiresAuth: true,
  },
  {
    path: "/thread/:threadId",
    component: ThreadDetailPage,
    requiresAuth: true,
  },
  { path: "/chat", component: ChatPage, requiresAuth: true },
  { path: "/settings", component: SettingsPage, requiresAuth: true },
  { path: "/admin/login", component: AdminLoginPage, guestOnly: true },
  {
    path: "/admin/dashboard",
    component: AdminDashboard,
    requiresAuth: true,
    requiresAdmin: true,
  },
  { path: "*", component: NotFoundPage },
];

export default routes;
