import Link from "next/link";
import { AuthShell } from "@/components/auth/AuthShell";
import { ClerkAuth } from "@/components/auth/ClerkAuth";

export const metadata = { title: "Create an account — Watchdog" };

export default function SignUpPage() {
  return (
    <AuthShell
      title="Create an account"
      subtitle="Start watching your certificates, domains and headers in one place."
      footer={
        <>
          Already have an account?{" "}
          <Link href="/signin" className="font-medium text-brand">
            Sign in
          </Link>
        </>
      }
    >
      <ClerkAuth mode="signup" />
    </AuthShell>
  );
}
