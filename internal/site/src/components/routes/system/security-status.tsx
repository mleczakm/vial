import { useEffect, useState } from "react"
import { Trans } from "@lingui/react/macro"
import { ShieldAlertIcon, ShieldCheckIcon } from "lucide-react"
import type { ClientResponseError } from "pocketbase"
import { pb } from "@/lib/api"
import { Card } from "@/components/ui/card"

type SourceGap = { source: string; time: number; reason: string }
type SecurityStatus = {
	scannedAt: number
	receivedAt: number
	incomplete: boolean
	hostLogStatus: string
	dockerStatus: string
	unavailableSources: string[] | null
	recentGaps: SourceGap[] | null
}
type SecurityStatusResponse = { enabled: boolean; status: SecurityStatus | null }

export function SecuritySourceStatus({ systemId, isOnline }: { systemId: string; isOnline: boolean }) {
	const [data, setData] = useState<SecurityStatusResponse | null>(null)
	const [error, setError] = useState(false)
	const [now, setNow] = useState(() => Date.now())

	useEffect(() => {
		let active = true
		let request: AbortController | undefined
		setData(null)
		setError(false)
		const refresh = () => {
			request?.abort()
			const current = new AbortController()
			request = current
			const timeout = window.setTimeout(() => current.abort(), 15000)
			setNow(Date.now())
			pb.send<SecurityStatusResponse>("/api/beszel/security/status", {
				query: { system: systemId },
				requestKey: null,
				signal: current.signal,
			})
				.then((response) => {
					if (active && request === current) {
						setData(response)
						setError(false)
					}
				})
				.catch((err: ClientResponseError) => {
					if (!active || request !== current) return
					if ([401, 403, 404].includes(err.status)) {
						// A paused system or revoked access invalidates the previous snapshot.
						setData(null)
						setError(false)
						return
					}
					setError(true)
				})
				.finally(() => window.clearTimeout(timeout))
		}
		refresh()
		const timer = window.setInterval(refresh, 30000)
		return () => {
			active = false
			request?.abort()
			window.clearInterval(timer)
		}
	}, [systemId])

	if (data?.enabled === false || (!data && !error)) return null
	const status = data?.enabled ? data.status : null
	const stale = !isOnline || !status?.scannedAt || !status.receivedAt || now - status.receivedAt * 1000 > 180000
	const gaps = status?.recentGaps ?? []
	const unavailable = status?.unavailableSources ?? []
	const needsAttention =
		error ||
		stale ||
		!status ||
		status.incomplete ||
		status.hostLogStatus !== "available" ||
		status.dockerStatus !== "available" ||
		gaps.length > 0
	const Icon = needsAttention ? ShieldAlertIcon : ShieldCheckIcon

	return (
		<Card className="p-4 sm:px-6 sm:py-5" aria-live="polite">
			<div className="flex items-start gap-3">
				<Icon
					className={needsAttention ? "size-5 shrink-0 text-amber-600" : "size-5 shrink-0 text-green-600"}
					aria-hidden="true"
				/>
				<div className="min-w-0 space-y-2 text-sm">
					<h3 className="font-semibold">
						<Trans>Security log sources</Trans>
					</h3>
					{error && (
						<p>
							<Trans>Unable to refresh the security source status.</Trans>
						</p>
					)}
					{!status ? (
						data?.enabled && (
							<p>
								<Trans>Waiting for the first security scan.</Trans>
							</p>
						)
					) : (
						<>
							{stale && (
								<p>
									<Trans>Security scan status is not current. Check the agent connection.</Trans>
								</p>
							)}
							{status.incomplete && (
								<p>
									<Trans>The latest scan was incomplete. Some sources may not have been fully checked.</Trans>
								</p>
							)}
							{status.scannedAt > 0 && status.receivedAt > 0 && (
								<p className="text-muted-foreground">
									<Trans>Last scan received:</Trans> {new Date(status.receivedAt * 1000).toLocaleString()}
								</p>
							)}
							<p>
								<Trans>Host authentication logs:</Trans>{" "}
								{status.hostLogStatus === "available" ? (
									<Trans>Available</Trans>
								) : status.hostLogStatus === "incomplete" ? (
									<Trans>Incomplete</Trans>
								) : status.hostLogStatus === "unavailable" ? (
									<Trans>Unavailable</Trans>
								) : (
									<Trans context="Security log source">Unknown</Trans>
								)}
							</p>
							<p>
								<Trans>Container runtime:</Trans>{" "}
								{status.dockerStatus === "available" ? (
									<Trans>Available</Trans>
								) : status.dockerStatus === "unavailable" ? (
									<Trans>Unavailable</Trans>
								) : status.dockerStatus === "unconfigured" ? (
									<Trans>Not configured</Trans>
								) : (
									<Trans context="Security log source">Unknown</Trans>
								)}
							</p>
							{unavailable.length > 0 && (
								<p className="break-words">
									<Trans>Container sources not fully checked:</Trans> {unavailable.join(", ")}
								</p>
							)}
							{gaps.length > 0 && (
								<div>
									<p>
										<Trans>Some log entries may have been missed while a Docker log cursor was recovered:</Trans>
									</p>
									<ul className="list-disc ps-5 mt-1 break-words">
										{gaps.map((gap, i) => (
											<li key={`${gap.source}-${gap.time}-${i}`}>
												{gap.source} — {new Date(gap.time * 1000).toLocaleString()} —{" "}
												{gap.reason === "cursor_missing" ? (
													<Trans>Cursor no longer available</Trans>
												) : gap.reason === "cursor_stalled" ? (
													<Trans>Cursor could not advance</Trans>
												) : (
													<Trans>Unknown cause</Trans>
												)}
											</li>
										))}
									</ul>
								</div>
							)}
							{!needsAttention && (
								<p>
									<Trans>The latest scan completed.</Trans>
								</p>
							)}
						</>
					)}
				</div>
			</div>
		</Card>
	)
}
