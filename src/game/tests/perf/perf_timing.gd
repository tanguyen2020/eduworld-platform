extends RefCounted
## CI timing on a shared machine (PERFORMANCE_BUDGET §15 step 8, CONFIG_DEFAULTS `perf_timing_samples`): a UI update
## measured in a GdUnit test runs `SAMPLES` times in a row and the BEST (smallest) time is compared with the unchanged
## budget threshold. Load from other processes only ever adds time, and it comes in bursts that span several samples
## (a median of 5 still failed under load), so the best sample is the cost of the code itself: a real regression makes
## every sample slower and still fails. The FPS / frame time of the reference device stays a lab measurement.

## CONFIG_DEFAULTS `perf_timing_samples`.
const SAMPLES: int = 5


## The smallest of `samples` (ms); 0 when empty.
static func best(samples: Array[float]) -> float:
	if samples.is_empty():
		return 0.0
	var out: float = samples[0]
	for v: float in samples:
		out = minf(out, v)
	return out
