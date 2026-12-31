"use client";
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
      <Image
        src="/calendar.png"
        width={724}
        height={543}
        alt=""
        priority
        sizes="(max-width:760px) 95vw, 600px"
      />
      {active && <Scene />}
    </div>
  );
}
