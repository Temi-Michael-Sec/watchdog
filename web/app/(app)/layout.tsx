import type { ReactNode } from "react";
import { AppSidebar } from "@/components/AppSidebar";
import { ToastProvider } from "@/components/ui/Toast";
import { authConfigured } from "@/lib/clerk";

export default async function AppLayout({ children }: LayoutProps<"/">) {
  return (
    <ToastProvider>
      <div className="flex min-h-screen bg-canvas">
        <AppSidebar user={await currentUser()} />
        <main className="flex flex-1 flex-col gap-6 p-8">{children}</main>
      </div>
    </ToastProvider>
  );
}

// The signed-in user for the sidebar footer, or a neutral default in
// development mode. Kept here (not in the component) so the component stays a
// plain presentational piece and no Clerk import reaches a build without keys.
async function currentUser(): Promise<{ name: string; email: string }> {
  const fallback = { name: "Signed-in user", email: "you@example.com" };
  if (!authConfigured) return fallback;

  const { currentUser: clerkUser } = await import("@clerk/nextjs/server");
  const user = await clerkUser();
  if (!user) return fallback;

  const email = user.primaryEmailAddress?.emailAddress ?? fallback.email;
  const name =
    [user.firstName, user.lastName].filter(Boolean).join(" ") ||
    user.username ||
    email;
  return { name, email };
}

export type { ReactNode };
