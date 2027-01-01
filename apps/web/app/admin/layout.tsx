import { connection } from "next/server";
import type { ReactNode } from "react";
import AdminShell from "./shell";

export default async function AdminLayout({
  children,
}: {
  children: ReactNode;
}) {
  await connection();
  return (
    <AdminShell synthetic={process.env.LINK_MODE !== "real"}>
      {children}
    </AdminShell>
  );
}
