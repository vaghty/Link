"use client";

import { Canvas, useFrame } from "@react-three/fiber";
import { useRef } from "react";
import { DoubleSide, type MeshBasicMaterial, type PlaneGeometry } from "three";

type Props = { onFinish: () => void };

// Keep the glass poster visible. The sheet is hinged between its two rings.
function Sheet({ onFinish }: Props) {
  const paper = useRef<PlaneGeometry>(null);
  const surface = useRef<MeshBasicMaterial>(null);
  useFrame(({ clock, invalidate }) => {
    if (!paper.current || !surface.current) return;
    const progress = Math.min(clock.elapsedTime / 1.1, 1);
    const { position, uv } = paper.current.attributes;
    const angle = Math.PI * progress;
    surface.current.opacity = 0.8 * Math.sin(angle);
    for (let i = 0; i < position.count; i++) {
      const depth = 1 - uv.getY(i);
      const bend = angle - 0.55 * depth * Math.sin(angle);
      position.setXYZ(
        i,
        (uv.getX(i) - 0.5) * 2.42 - 0.11 - 0.2 * depth * Math.cos(bend),
        0.76 - 1.73 * depth * Math.cos(bend),
        1.73 * depth * Math.sin(bend),
      );
    }
    position.needsUpdate = true;
    if (progress < 1) invalidate();
    else onFinish();
  });
  return (
    <mesh frustumCulled={false}>
      <planeGeometry ref={paper} args={[1, 1, 1, 32]} />
      <meshBasicMaterial
        ref={surface}
        transparent
        opacity={0}
        side={DoubleSide}
        color="#eef5ff"
      />
    </mesh>
  );
}

export default function Scene({ onFinish }: Props) {
  return (
    <div className="absolute inset-0 pointer-events-none">
      <Canvas
        camera={{ position: [0, 0, 5], fov: 33.4 }}
        dpr={[1, 1.5]}
        frameloop="demand"
      >
        <Sheet onFinish={onFinish} />
      </Canvas>
    </div>
  );
}
