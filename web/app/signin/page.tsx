import Link from "next/link";
import { AuthShell } from "@/components/auth/AuthShell";
import { ClerkAuth } from "@/components/auth/ClerkAuth";

export const metadata = { title: "Sign in — Watchdog" };

export default function SignInPage() {
  return (
    <AuthShell
      title="Sign in"
      subtitle="Certificates, domain registration and security headers for every site you run — on one page."
      footer={
        <>
          No account yet?{" "}
          <Link href="/signup" className="font-medium text-brand">
            Create one
          </Link>
        </>
      }
    >
      <ClerkAuth mode="signin" />
    </AuthShell>
  );
}
