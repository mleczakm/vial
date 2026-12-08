import { t } from "@lingui/core/macro"
import { Trans, useLingui } from "@lingui/react/macro"
import { useStore } from "@nanostores/react"
import { XIcon } from "lucide-react"
import React, { type JSX, memo, useCallback, useEffect, useState } from "react"
import { $chartTime, $containerFilter, $maxValues } from "@/lib/stores"
import { useIntersectionObserver } from "@/lib/use-intersection-observer"
import { cn } from "@/lib/utils"
import Spinner from "../../spinner"
import { Button } from "../../ui/button"
import { Card, CardDescription, CardHeader, CardTitle } from "../../ui/card"
import { ChartAverage, ChartMax } from "../../ui/icons"
import { Input } from "../../ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "../../ui/select"

export function FilterBar({ store = $containerFilter }: { store?: typeof $containerFilter }) {
	const storeValue = useStore(store)
	const [inputValue, setInputValue] = useState(storeValue)
	const { t } = useLingui()

	useEffect(() => {
		setInputValue(storeValue)
	}, [storeValue])

	useEffect(() => {
		if (inputValue === storeValue) {
			return
		}
		const handle = window.setTimeout(() => store.set(inputValue), 80)
		return () => clearTimeout(handle)
	}, [inputValue, storeValue, store])

	const handleChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
		const value = e.target.value
		setInputValue(value)
	}, [])

	const handleClear = useCallback(() => {
		setInputValue("")
		store.set("")
	}, [store])

	return (
		<>
			<Input
				placeholder={t`Filter...`}
				className="ps-4 pe-8 w-full sm:w-44"
				onChange={handleChange}
				value={inputValue}
			/>
			{inputValue && (
				<Button
					type="button"
					variant="ghost"
					size="icon"
					aria-label="Clear"
					className="absolute right-1 top-1/2 -translate-y-1/2 h-7 w-7 text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-100"
					onClick={handleClear}
				>
					<XIcon className="h-4 w-4" />
				</Button>
			)}
		</>
	)
}

export const SelectAvgMax = memo(({ max }: { max: boolean }) => {
	const Icon = max ? ChartMax : ChartAverage
	return (
		<Select value={max ? "max" : "avg"} onValueChange={(e) => $maxValues.set(e === "max")}>
			<SelectTrigger className="relative ps-10 pe-5 w-full sm:w-44">
				<Icon className="h-4 w-4 absolute start-4 top-1/2 -translate-y-1/2 opacity-85" />
				<SelectValue />
			</SelectTrigger>
			<SelectContent>
				<SelectItem key="avg" value="avg">
					<Trans>Average</Trans>
				</SelectItem>
				<SelectItem key="max" value="max">
					<Trans comment="Chart select field. Please try to keep this short.">Max 1 min</Trans>
				</SelectItem>
			</SelectContent>
		</Select>
	)
})

export function ChartCard({
	title,
	description,
	children,
	grid,
	empty,
	cornerEl,
	legend,
	className,
	maxSelectable = true,
}: {
	title: string
	description: React.ReactNode
	children: React.ReactNode
	grid?: boolean
	empty?: boolean
	cornerEl?: JSX.Element | null
	legend?: boolean
	className?: string
	maxSelectable?: boolean
}) {
	const { isIntersecting, ref } = useIntersectionObserver({
		rootMargin: "160px 0px",
		initialIsIntersecting: typeof IntersectionObserver === "undefined",
	})
	const max = useStore($maxValues)
	const chartTime = useStore($chartTime)
	const selector = maxSelectable && !["1m", "1h"].includes(chartTime) ? <SelectAvgMax max={max} /> : null

	return (
		<Card
			className={cn(
				"px-3 py-5 sm:py-6 sm:px-6 odd:last-of-type:col-span-full min-h-full",
				{ "col-span-full": !grid },
				className
			)}
			ref={ref}
		>
			<CardHeader className="gap-1.5 relative p-0 mb-3 sm:mb-4">
				<CardTitle>{title}</CardTitle>
				<CardDescription>{description}</CardDescription>
				{(cornerEl || selector) && (
					<div className="flex flex-wrap gap-2 sm:justify-end my-1">
						{cornerEl}
						{selector}
					</div>
				)}
			</CardHeader>
			<div className={cn("ps-0 -me-1 -ms-3.5 relative group/chart", legend ? "h-54 md:h-56" : "h-48 md:h-52")}>
				<div className="pointer-events-none absolute inset-0 group-has-[[data-chart-ready]]/chart:invisible group-has-[[data-chart-ready]]/chart:opacity-0 motion-safe:transition-[opacity,visibility] motion-safe:duration-200">
					{empty ? (
						<Spinner msg={t`Waiting for enough records to display`} />
					) : (
						<div
							data-chart-placeholder
							aria-hidden="true"
							className="absolute inset-x-4 top-3 bottom-4 flex flex-col gap-3"
						>
							<div className="grid flex-1 grid-rows-4">
								{[0, 1, 2, 3].map((row) => (
									<div key={row} className="flex items-start gap-3">
										<span className="-mt-0.5 h-1 w-6 rounded-full bg-muted-foreground/15" />
										<span className="flex-1 border-t border-border/60" />
									</div>
								))}
								<div className="ms-9 border-t border-border/60" />
							</div>
							<div className="ms-9 flex justify-between">
								{[0, 1, 2, 3, 4].map((tick) => (
									<span key={tick} className="h-1 w-7 rounded-full bg-muted-foreground/15" />
								))}
							</div>
						</div>
					)}
				</div>
				{isIntersecting && children}
			</div>
		</Card>
	)
}
