export function clipChartSamples<Sample extends { created: number }>(data: Sample[], start?: number): Sample[] {
	if (start === undefined || !data.length || data[0].created >= start) {
		return data
	}
	const firstVisible = data.findIndex((sample) => sample.created >= start)
	return firstVisible < 0 ? [] : data.slice(firstVisible)
}
