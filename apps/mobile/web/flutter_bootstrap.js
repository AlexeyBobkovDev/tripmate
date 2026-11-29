{{flutter_js}}
{{flutter_build_config}}

// No service worker: the app loads fresh code on every visit, so a deploy never
// leaves a stale build in the browser cache, and no background worker is kept
// alive in memory on the phone.
_flutter.loader.load();
