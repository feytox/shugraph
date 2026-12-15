export function ShuGraphMark({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 26 26"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      aria-hidden="true"
    >
      <path d="M3 5v16M13 5v6m0 4v6M23 5v6m0 4v6M5 23h6m4 0h6M4.42 4.42l7.16 7.16M14.42 4.42l7.16 7.16" />
      <circle cx="3" cy="3" r="1.85" />
      <circle cx="13" cy="3" r="1.85" />
      <circle cx="23" cy="3" r="1.85" />
      <circle cx="13" cy="13" r="1.85" />
      <circle cx="23" cy="13" r="1.85" />
      <circle cx="3" cy="23" r="1.85" />
      <circle cx="13" cy="23" r="1.85" />
      <circle cx="23" cy="23" r="1.85" />
    </svg>
  );
}
