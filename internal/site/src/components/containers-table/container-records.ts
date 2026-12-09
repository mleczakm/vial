import type { ContainerRecord } from "@/types"

export function mergeContainerRecords(previous: ContainerRecord[], items: ContainerRecord[], systemId?: string) {
	// Systems report independently, and the API returns rows in no particular order.
	const latestBySystem = new Map<string, number>()
	for (const item of items) {
		latestBySystem.set(item.system, Math.max(item.updated, latestBySystem.get(item.system) ?? 0))
	}
	const isFresh = (item: ContainerRecord) => {
		const latest = latestBySystem.get(item.system)
		return latest !== undefined && latest - item.updated < 70_000
	}

	const result = items.filter(isFresh)
	const receivedIds = new Set(items.map((item) => item.id))
	for (const item of previous) {
		if (systemId && item.system !== systemId) {
			result.push(item)
		} else if (!receivedIds.has(item.id) && isFresh(item)) {
			result.push(item)
		}
	}
	return result
}
