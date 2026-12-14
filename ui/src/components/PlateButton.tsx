import { useLayoutEffect, useRef, useState } from "react";

const H = 35;
const P = 15;
const MID = H / 2;
const TIP_R = 3;
const TIP_INSET = 13;
const TEXT_PAD = 20;

type PlateButtonProps = {
  onClick: () => void;
  label: string;
};

export function PlateButton({ onClick, label }: PlateButtonProps) {
  const textRef = useRef<SVGTextElement>(null);
  const [innerWidth, setInnerWidth] = useState(100);
  const [clicked, setClicked] = useState(false);

  useLayoutEffect(() => {
    if (textRef.current) {
      setInnerWidth(Math.ceil(textRef.current.getBBox().width) + TEXT_PAD * 2);
    }
  }, [label]);

  const svgWidth = innerWidth + 2 * P;

  const points = [
    `0,${MID}`,
    `${P},0`,
    `${innerWidth + P},0`,
    `${svgWidth},${MID}`,
    `${innerWidth + P},${H}`,
    `${P},${H}`,
  ].join(" ");

  return (
    <button
      onClick={() => {
        if (clicked) return;
        setClicked(true);
        setTimeout(() => {
          setClicked(false);
          onClick();
        }, 300);
      }}
      className={`plate-button${clicked ? " plate-button-clicked" : ""}`}
    >
      <svg
        width={svgWidth}
        height={H}
        viewBox={`0 0 ${svgWidth} ${H}`}
        overflow="visible"
      >
        <defs>
          {/* Horizontal, bright on left — default (plate "facing" left) */}
          <linearGradient id="plate-gold-a" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%"   stopColor="#f0d060" />
            <stop offset="25%"  stopColor="#c9a200" />
            <stop offset="65%"  stopColor="#b08800" />
            <stop offset="100%" stopColor="#8a6400" />
          </linearGradient>
          {/* Horizontal, bright on right — hover (plate "facing" right) */}
          <linearGradient id="plate-gold-b" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%"   stopColor="#8a6400" />
            <stop offset="35%"  stopColor="#b08800" />
            <stop offset="75%"  stopColor="#c9a200" />
            <stop offset="100%" stopColor="#f0d060" />
          </linearGradient>
          <linearGradient id="plate-gold-glow" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%"   stopColor="#c9a200" stopOpacity="0.2" />
            <stop offset="50%"  stopColor="#f0d060" stopOpacity="0.07" />
            <stop offset="100%" stopColor="#c9a200" stopOpacity="0.2" />
          </linearGradient>
        </defs>

        {/* Dark plate background */}
        <polygon points={points} fill="#16130a" />

        {/* Subtle warm inner glow */}
        <polygon points={points} fill="url(#plate-gold-glow)" />

        {/* Shadow layer — dark stroke behind the gold makes the border look raised */}
        <polygon points={points} fill="none" stroke="rgba(0,0,0,0.7)" strokeWidth={5} />

        {/* Gold border — left-bright (default), fades out on hover */}
        <polygon
          points={points}
          fill="none"
          stroke="url(#plate-gold-a)"
          strokeWidth={2}
          className="plate-border-a"
        />

        {/* Gold border — right-bright (hover), fades in on hover */}
        <polygon
          points={points}
          fill="none"
          stroke="url(#plate-gold-b)"
          strokeWidth={2}
          className="plate-border-b"
        />

        {/* Tip circles */}
        <circle cx={TIP_INSET} cy={MID} r={TIP_R} fill="#c9a200" />
        <circle cx={svgWidth - TIP_INSET} cy={MID} r={TIP_R} fill="#c9a200" />

        {/* Label — also used for measurement before first paint */}
        <text
          ref={textRef}
          x={svgWidth / 2}
          y={MID + 1}
          textAnchor="middle"
          dominantBaseline="central"
          fill="white"
          fontSize="13"
          fontFamily="'Special Elite', serif"
          letterSpacing="2"
        >
          {label}
        </text>
      </svg>
    </button>
  );
}
