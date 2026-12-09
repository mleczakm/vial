import { expect, test } from "bun:test"
import { mergeContainerRecords } from "../src/components/containers-table/container-records"
import type { ContainerRecord } from "../src/types"

const row = (id: string, system: string, updated: number) => ({ id, system, updated }) as ContainerRecord

test("filters unordered containers using each system's newest update", () => {
	const old = row("old", "a", 30_000)
	const latest = row("latest", "a", 100_000)
	const slower = row("slower", "b", 20_000)
	expect(mergeContainerRecords([], [old, latest, slower])).toEqual([latest, slower])
})

test("a system refresh replaces matching rows and preserves other systems", () => {
	const old = row("id", "a", 1_000)
	const updated = row("id", "a", 100_000)
	const other = row("other", "b", 1_000)
	expect(mergeContainerRecords([old, other], [updated], "a")).toEqual([updated, other])
	expect(mergeContainerRecords([old, other], [], "a")).toEqual([other])
	expect(mergeContainerRecords([old, other], [])).toEqual([])
})
