// "Nessuna canzone", "1 canzone", "3 canzoni": the count agrees with its number.
export function songCount(n: number): string {
	if (n === 0) return 'Nessuna canzone';
	return n === 1 ? '1 canzone' : `${n} canzoni`;
}
