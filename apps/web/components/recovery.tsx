"use client";
import Link from "next/link";
import { Problem, message } from "@/lib/api";
import { Button } from "@ui/button";
export function Recovery({
  error,
  retry,
}: {
  error: unknown;
  retry?: () => void;
}) {
  if (!error) return <p role="status">در حال دریافت…</p>;
  return (
    <div className="stack">
      <p className="error" role="alert">
        {message(error)}
      </p>
      {error instanceof Problem && error.status === 401 ? (
        <Link href={"/verify?next=" + encodeURIComponent(location.pathname)}>
          ورود با شماره همراه
        </Link>
      ) : (
        retry && (
          <Button variant="outline" onClick={() => retry()}>
            تلاش دوباره
          </Button>
        )
      )}
    </div>
  );
}
