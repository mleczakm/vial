import { useId } from "react"

const d = "M0 21h14.6l9.4 31.5L33.4 21H48L31 73.1H17ZM56 21h13.4v52.1H56ZM56 0h13.4v13.4H56ZM79 47.05a26.05 26.05 0 1 1 52.1 0a26.05 26.05 0 1 1-52.1 0ZM92.35 47.05a12.65 12.65 0 1 0 25.3 0a12.65 12.65 0 1 0-25.3 0ZM117.65 21h13.4v52.1h-13.4ZM139 0h13.4v73.1H139Z"

export function Logo({ className }: { className?: string }) {
	const id = useId()

	return (
		// "vial" wordmark (Vial is a fork of Beszel)
		<svg role="img" aria-label="Vial" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 153 75" className={className}>
			<defs>
				<linearGradient id={id} x1="0%" y1="20%" x2="100%" y2="120%">
					<stop offset="10%" style={{ stopColor: "#747bff" }} />
					<stop offset="90%" style={{ stopColor: "#24eb5c" }} />
				</linearGradient>
			</defs>
			<path
				className="duration-250 group-hover:opacity-0 group-hover:ease-in ease-out"
				d={d}
			/>
			<path
				className="opacity-0 duration-250 group-hover:opacity-100 ease-in-out"
				fill={`url(#${id})`}
				d={d}
			/>
		</svg>
	)
}
