"use client";
import { Canvas, useFrame } from "@react-three/fiber";
import { useRef } from "react";
import type { Group } from "three";
function Calendar() {
  const model = useRef<Group>(null);
  useFrame(({ clock, invalidate }) => {
    const t = Math.min(1, clock.elapsedTime / 1.2);
    if (model.current)
      model.current.rotation.y = -0.18 + 0.52 * Math.sin(Math.PI * t);
    if (t < 1) invalidate();
  });
  return (
    <group ref={model} rotation={[-0.12, -0.18, 0.08]}>
      <mesh>
        <boxGeometry args={[3, 2.55, 0.24]} />
        <meshPhysicalMaterial color="#2046ed" roughness={0.14} clearcoat={1} />
      </mesh>
      <mesh position={[0, -0.2, 0.16]}>
        <boxGeometry args={[2.9, 2, 0.1]} />
        <meshPhysicalMaterial color="#eff7ff" roughness={0.1} clearcoat={1} />
      </mesh>
      {[-0.9, 0.9].map((x) => (
        <mesh key={x} position={[x, 1.24, 0.07]} rotation={[0, 1.571, 0]}>
          <torusGeometry args={[0.32, 0.07, 16, 48]} />
          <meshStandardMaterial color="#98baf7" />
        </mesh>
      ))}
      {Array.from({ length: 9 }, (_, i) => (
        <mesh
          key={i}
          position={[
            ((i % 3) - 1) * 0.79,
            0.45 - Math.floor(i / 3) * 0.63,
            0.22,
          ]}
        >
          <boxGeometry args={[0.56, 0.4, 0.05]} />
          <meshStandardMaterial color={i === 4 ? "#2046ed" : "#bbd3ff"} />
        </mesh>
      ))}
    </group>
  );
}
export default function Scene() {
  return (
    <div className="absolute inset-0">
      <Canvas
        camera={{ position: [0, 0, 5], fov: 44 }}
        dpr={[1, 1.5]}
        frameloop="demand"
      >
        <color attach="background" args={["#ffffff"]} />
        <ambientLight intensity={1.55} />
        <directionalLight position={[3, 6, 7]} intensity={2.3} />
        <Calendar />
      </Canvas>
    </div>
  );
}
