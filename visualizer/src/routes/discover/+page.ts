import type { CompressedGraphEntry } from '../../types';

/** @type {import('./$types').PageLoad} */
export const load = async ({ fetch }) => {
	try {
		const response = await fetch('/v1/graph');
		if (!response.ok) throw new Error(`HTTP ${response.status}`);
		const graph: CompressedGraphEntry = await response.json();
		return { graph };
	} catch (err) {
		console.error(err);
		return { graph: undefined };
	}
};
