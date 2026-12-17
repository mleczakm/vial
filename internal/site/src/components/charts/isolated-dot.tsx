import { Fragment } from "react"

type IsolatedDotProps = {
	key: string
	cx: number
	cy: number
	stroke: string
	index: number
	points: { y?: number | null }[]
}

const hasValue = (point?: { y?: number | null }) => typeof point?.y === "number" && Number.isFinite(point.y)

/** Recharts leaves an isolated sample with no line segment. Draw a dot at that sample. */
export function isolatedDot({ key, cx, cy, stroke, index, points }: IsolatedDotProps) {
	if (!hasValue(points[index]) || hasValue(points[index - 1]) || hasValue(points[index + 1])) {
		return <Fragment key={key} />
	}
	return <circle key={key} cx={cx} cy={cy} r={2} fill={stroke} />
}
