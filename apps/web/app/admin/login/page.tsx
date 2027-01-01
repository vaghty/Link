import { AdminLogin } from "./form";
import { connection } from "next/server";
import Link from "next/link";

export default async function Page() {
  await connection();
  return process.env.LINK_MODE === "real" ? (
    <AdminLogin />
  ) : (
    <section className="stack">
      <h1>ورود مدیر آزمایشی</h1>
      <Link href="/verify?next=admin">ورود با شماره آزمایشی</Link>
    </section>
  );
}
