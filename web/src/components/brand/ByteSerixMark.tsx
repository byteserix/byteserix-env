import type { SVGProps } from "react";

interface ByteSerixMarkProps extends SVGProps<SVGSVGElement> {
  size?: number;
}

export function ByteSerixMark({
  size = 22,
  className = "",
  ...props
}: ByteSerixMarkProps) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
      className={className}
      {...props}
    >
      <rect
        x="2"
        y="2"
        width="20"
        height="20"
        rx="4"
        stroke="currentColor"
        strokeWidth="1.75"
      />
      <rect x="6.5" y="6.5" width="4.5" height="4.5" rx="0.75" fill="currentColor" />
      <rect x="13" y="6.5" width="4.5" height="4.5" rx="0.75" fill="var(--accent)" />
      <rect x="6.5" y="13" width="4.5" height="4.5" rx="0.75" fill="currentColor" />
      <rect
        x="13.5"
        y="13.5"
        width="3.5"
        height="3.5"
        rx="0.5"
        stroke="currentColor"
        strokeWidth="1.25"
      />
    </svg>
  );
}
