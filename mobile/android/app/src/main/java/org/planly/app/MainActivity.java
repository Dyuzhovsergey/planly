package org.planly.app;

import android.content.Intent;
import android.graphics.Rect;
import android.os.Build;
import android.os.Bundle;
import android.view.View;
import android.view.WindowManager;
import android.webkit.CookieManager;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebView;
import androidx.activity.OnBackPressedCallback;
import androidx.core.graphics.Insets;
import androidx.core.view.DisplayCutoutCompat;
import androidx.core.view.ViewCompat;
import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsCompat;
import androidx.core.view.WindowInsetsControllerCompat;
import com.getcapacitor.BridgeActivity;
import com.getcapacitor.BridgeWebViewClient;

/** Hosts the bundled React UI while keeping API requests on the real HTTPS server. */
public class MainActivity extends BridgeActivity {
    private String cutoutStyle = "";

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        registerPlugin(PlanlyPushPlugin.class);
        super.onCreate(savedInstanceState);
        if (bridge == null) return;

        View content = findViewById(android.R.id.content);
        String hostname = bridge.getConfig().getHostname();
        bridge.setWebViewClient(new BridgeWebViewClient(bridge) {
            @Override
            public void onPageFinished(WebView view, String url) {
                super.onPageFinished(view, url);
                // Insets can arrive before the first document, and reloads replace its styles.
                cutoutStyle = "";
                ViewCompat.requestApplyInsets(content);
            }

            @Override
            public WebResourceResponse shouldInterceptRequest(WebView view, WebResourceRequest request) {
                android.net.Uri url = request.getUrl();
                if (ApiRoute.usesNetwork(hostname, url.getScheme(), url.getHost(), url.getPort(), url.getPath())) {
                    // Returning null lets WebView use real HTTPS, including its HttpOnly cookie jar.
                    // Other paths remain bundled assets, including React's client-side routes.
                    return null;
                }
                return super.shouldInterceptRequest(view, request);
            }
        });

        WebView webView = bridge.getWebView();
        WindowCompat.setDecorFitsSystemWindows(getWindow(), false);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            WindowManager.LayoutParams layout = getWindow().getAttributes();
            layout.layoutInDisplayCutoutMode = Build.VERSION.SDK_INT >= Build.VERSION_CODES.R
                ? WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_ALWAYS
                : WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES;
            getWindow().setAttributes(layout);
        }
        content.setBackgroundResource(R.color.ic_launcher_background);
        WindowCompat.getInsetsController(getWindow(), content).setAppearanceLightStatusBars(false);
        WindowCompat.getInsetsController(getWindow(), content).setAppearanceLightNavigationBars(false);
        // MainActivity owns these insets. SystemBars must not subtract the IME height again.
        ViewCompat.setOnApplyWindowInsetsListener(content, (view, windowInsets) -> {
            Insets insets = windowInsets.getInsets(
                WindowInsetsCompat.Type.displayCutout() | WindowInsetsCompat.Type.ime()
            );
            // Let the header use both sides of the camera. Keep landscape and IME padding native.
            view.setPadding(insets.left, 0, insets.right, insets.bottom);
            applyCutout(webView, windowInsets.getDisplayCutout(), insets);
            return WindowInsetsCompat.CONSUMED;
        });
        ViewCompat.requestApplyInsets(content);
        hideSystemBars();

        getOnBackPressedDispatcher().addCallback(this, new OnBackPressedCallback(true) {
            @Override
            public void handleOnBackPressed() {
                WindowInsetsCompat insets = ViewCompat.getRootWindowInsets(content);
                if (insets != null && insets.isVisible(WindowInsetsCompat.Type.ime())) {
                    WindowCompat.getInsetsController(getWindow(), content).hide(WindowInsetsCompat.Type.ime());
                    return;
                }
                webView.evaluateJavascript(
                    "(() => { const dialog = document.querySelector('[role=dialog], [role=alertdialog]'); if (!dialog) return false; "
                        + "dialog.dispatchEvent(new KeyboardEvent('keydown', {key:'Escape', bubbles:true, cancelable:true})); return true; })()",
                    handled -> {
                        if ("true".equals(handled)) return;
                        if (webView.canGoBack()) webView.goBack();
                        else finish();
                    }
                );
            }
        });
    }

    private void applyCutout(WebView webView, DisplayCutoutCompat cutout, Insets insets) {
        int width = getWindow().getDecorView().getWidth();
        if (width == 0) width = getResources().getDisplayMetrics().widthPixels;
        int left = width;
        int right = 0;
        if (cutout != null && insets.top > 0) {
            for (Rect rect : cutout.getBoundingRects()) {
                if (rect.top >= insets.top || rect.isEmpty()) continue;
                left = Math.min(left, rect.left);
                right = Math.max(right, rect.right);
            }
        }
        float density = getResources().getDisplayMetrics().density;
        DisplayInsets safe = new DisplayInsets(
            insets.top, left - insets.left, width - insets.right - right, right > 0, density
        );
        String style = "if(document.documentElement){const s=document.documentElement.style;"
            + "s.setProperty('--planly-cutout-top','" + safe.top + "px');"
            + "s.setProperty('--planly-header-top','" + safe.headerTop + "px');"
            + "s.setProperty('--planly-brand-space','" + (safe.brandSpace > 0 ? safe.brandSpace + "px" : "none") + "');}";
        if (style.equals(cutoutStyle)) return;
        cutoutStyle = style;
        webView.evaluateJavascript(style, null);
    }

    @Override
    protected void onNewIntent(Intent intent) {
        setIntent(intent);
        super.onNewIntent(intent);
    }

    @Override
    public void onWindowFocusChanged(boolean hasFocus) {
        super.onWindowFocusChanged(hasFocus);
        if (hasFocus && bridge != null) hideSystemBars();
    }

    private void hideSystemBars() {
        WindowInsetsControllerCompat controller =
            WindowCompat.getInsetsController(getWindow(), getWindow().getDecorView());
        // A swipe reveals temporary overlays without resizing the app's content.
        controller.setSystemBarsBehavior(WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE);
        controller.hide(WindowInsetsCompat.Type.systemBars());
    }

    @Override
    public void onPause() {
        super.onPause();
        // Persist server session cookies before Android may stop the process.
        CookieManager.getInstance().flush();
    }
}
