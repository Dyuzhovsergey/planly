package org.planly.app;

import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;
import org.junit.Test;

public class ApiRouteTest {
    private static final String HOST = "planly-planly.duckdns.org";

    @Test
    public void apiAndAvatarRequestsUseRealHttps() {
        assertTrue(ApiRoute.usesNetwork(HOST, "https", HOST, -1, "/api/v1/me"));
        assertTrue(ApiRoute.usesNetwork(HOST, "https", HOST, 443, "/api/v1/me/avatar"));
    }

    @Test
    public void screensAndAssetsStayInsideApk() {
        for (String path : new String[] {"/", "/login", "/app", "/tasks", "/assets/app.js", "/apiary", "/api"}) {
            assertFalse(path, ApiRoute.usesNetwork(HOST, "https", HOST, -1, path));
        }
        assertFalse(ApiRoute.usesNetwork(HOST, "https", HOST, -1, null));
    }

    @Test
    public void insecureAndDifferentOriginsAreNotApiRoutes() {
        assertFalse(ApiRoute.usesNetwork(HOST, "http", HOST, -1, "/api/v1/me"));
        assertFalse(ApiRoute.usesNetwork(HOST, "https", "other.example", -1, "/api/v1/me"));
        assertFalse(ApiRoute.usesNetwork(HOST, "https", HOST, 8443, "/api/v1/me"));
    }
}
