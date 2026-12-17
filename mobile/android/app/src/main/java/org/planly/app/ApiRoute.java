package org.planly.app;

/** The only bundled-origin path prefix delegated to the public API server. */
final class ApiRoute {
    private ApiRoute() {}

    static boolean usesNetwork(String hostname, String scheme, String host, int port, String path) {
        return "https".equals(scheme)
            && hostname.equals(host)
            && (port == -1 || port == 443)
            && path != null
            && path.startsWith("/api/");
    }
}
