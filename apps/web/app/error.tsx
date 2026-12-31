"use client";
import { Frame } from "@/components/frame";
import { Button } from "@ui/button";
export default function ErrorPage({ reset }: { reset: () => void }) {
  return (
    <Frame title="مشکلی در نمایش صفحه پیش آمد">
      <Button onClick={reset}>تلاش دوباره</Button>
    </Frame>
  );
}
