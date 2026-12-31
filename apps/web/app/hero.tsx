"use client";
import { Check, Clock3 } from "lucide-react";
import Image from "next/image";
import dynamic from "next/dynamic";
import { useState, useRef, useEffect } from "react";
const Scene = dynamic(() => import("./scene"), { ssr: false });
export default function Hero() {
  const frame = useRef<HTMLDivElement>(null);
  const [active, set] = useState(false);
  useEffect(() => {
    const node = frame.current;
    if (!node || !window.IntersectionObserver) return;
    const media = matchMedia("(prefers-reduced-motion: reduce)");
    const device = navigator as Navigator & {
      connection?: { saveData: boolean };
      deviceMemory?: number;
    };
    if (
      media.matches ||
      device.connection?.saveData ||
      (device.deviceMemory ?? 8) < 4 ||
      device.hardwareConcurrency < 4
    )
      return;
    let visible = false;
    const observer = new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
      if (!visible) set(false);
    });
    observer.observe(node);
    function animate() {
      if (
        !media.matches &&
        visible &&
        document.createElement("canvas").getContext("webgl2")
      )
        set(true);
    }
    function stop() {
      if (media.matches) set(false);
    }
    media.addEventListener("change", stop);
    node.addEventListener("pointerdown", animate, { once: true });
    return () => {
      observer.disconnect();
      node.removeEventListener("pointerdown", animate);
      media.removeEventListener("change", stop);
    };
  }, []);
  return (
    <div ref={frame} aria-hidden="true" className="poster">
      <svg className="orbit" viewBox="0 0 600 450" fill="none">
        <path
          d="M62 357 C-102 351 219 42 439 25 Q600 12 556 159"
          stroke="currentColor"
          strokeDasharray="2 6"
          strokeLinecap="round"
          strokeWidth="1.7"
        />
        <path
          id="shine"
          d="M548 25q1 16 16 17q-15 1 -16 17q-1 -16 -16 -17q15 -1 16 -17"
          fill="currentColor"
        />
        <use href="#shine" x="-493" y="270" />
      </svg>
      <Image
        src="/calendar.png"
        width={724}
        height={543}
        alt=""
        preload
        sizes="(max-width:760px) 90vw, 560px"
      />
      {active && <Scene onFinish={() => set(false)} />}
      <div className="notice">
        <span>
          <Check strokeWidth={3} />
        </span>
        <div>
          نوبت ثبت شد
          <small>
            اصلاح مو · <bdi dir="ltr">۱۰:۳۰</bdi>
          </small>
        </div>
      </div>
      <div className="timeChip">
        <Clock3 />
        <bdi dir="ltr">۱۴:۰۰</bdi>
      </div>
    </div>
  );
}
