// Local CDN stand-in (LOCAL_DEVELOPMENT §3.1): CORS origin of the media responses (DEPLOYMENT §9 "CDN media/gói",
// ADR-0044). $cors_origin is the request's Origin when it is exactly one of the configured origins — the portal
// origins EW_CORS_ALLOWED_ORIGINS and the game Web origins EW_CORS_GAME_ORIGINS (comma-separated, from the environment
// of the cdn service through the `env` directives of nginx-main.conf, R3) — and empty otherwise, so nginx sends no
// Access-Control-Allow-Origin at all. Never "*", never credentials: a configured entry that is "*", has a path, a
// user-info part or a scheme other than http/https is ignored.

const ORIGIN = /^https?:\/\/[A-Za-z0-9.-]+(:[0-9]{1,5})?$/;

function allowedOrigins(env) {
  const raw = [env.EW_CORS_ALLOWED_ORIGINS, env.EW_CORS_GAME_ORIGINS].filter(Boolean).join(',');
  return raw
    .split(',')
    .map((s) => s.trim())
    .filter((s) => ORIGIN.test(s));
}

function originFor(origin, env) {
  if (typeof origin !== 'string' || !ORIGIN.test(origin)) return '';
  return allowedOrigins(env).indexOf(origin) >= 0 ? origin : '';
}

// corsOrigin is $cors_origin (js_set).
function corsOrigin(r) {
  return originFor(r.headersIn.Origin, process.env);
}

export default { corsOrigin, originFor, allowedOrigins };
