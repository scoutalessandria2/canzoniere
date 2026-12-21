import { error } from '@sveltejs/kit';
import { findSetlist } from '#lib/data.js';
import type { PageLoad } from './$types';

export const load: PageLoad = ({ params }) => {
	const setlist = findSetlist(params.name);
	if (!setlist) error(404, 'Scaletta non trovata');
	return { setlist };
};
