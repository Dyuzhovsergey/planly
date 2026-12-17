package org.planly.app;

import android.Manifest;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.os.Build;
import androidx.core.app.NotificationManagerCompat;
import com.getcapacitor.JSObject;
import com.getcapacitor.PermissionState;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import com.getcapacitor.annotation.Permission;
import com.getcapacitor.annotation.PermissionCallback;

@CapacitorPlugin(
    name = "PlanlyPush",
    permissions = @Permission(strings = Manifest.permission.POST_NOTIFICATIONS, alias = "notifications")
)
public class PlanlyPushPlugin extends Plugin {
    static final String OPEN_DATE = "org.planly.app.push.OPEN_DATE";
    static final String ENABLED = "enabled";
    static final String OWNER = "owner";

    static SharedPreferences preferences(Context context) {
        return context.getSharedPreferences("planly_push", Context.MODE_PRIVATE);
    }

    private boolean allowed() {
        return NotificationManagerCompat.from(getContext()).areNotificationsEnabled();
    }

    @PluginMethod
    public void status(PluginCall call) {
        JSObject result = new JSObject();
        result.put("available", PushTransport.available(getContext()));
        result.put("allowed", allowed());
        result.put("enabled", preferences(getContext()).getBoolean(ENABLED, false));
        call.resolve(result);
    }

    @PluginMethod
    public void requestPermission(PluginCall call) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU &&
            getPermissionState("notifications") != PermissionState.GRANTED) {
            requestPermissionForAlias("notifications", call, "permissionResult");
        } else {
            permissionResult(call);
        }
    }

    @PermissionCallback
    private void permissionResult(PluginCall call) {
        JSObject result = new JSObject();
        result.put("allowed", allowed());
        call.resolve(result);
    }

    @PluginMethod
    public void token(PluginCall call) {
        if (!allowed() || !PushTransport.available(getContext())) {
            call.reject("Push is unavailable");
            return;
        }
        PushTransport.token(value -> {
            JSObject result = new JSObject();
            result.put("token", value);
            call.resolve(result);
        }, () -> call.reject("Unable to register this device"));
    }

    @PluginMethod
    public void activate(PluginCall call) {
        String owner = call.getString("owner");
        if (owner == null || owner.isEmpty() || !allowed() || !PushTransport.available(getContext())) {
            call.reject("Push is unavailable");
            return;
        }
        preferences(getContext()).edit().putBoolean(ENABLED, true).putString(OWNER, owner).apply();
        call.resolve();
    }

    @PluginMethod
    public void deactivate(PluginCall call) {
        preferences(getContext()).edit().remove(OWNER).putBoolean(ENABLED, false).apply();
        NotificationManagerCompat.from(getContext()).cancelAll();
        call.resolve();
    }

    @PluginMethod
    public void consumeOpenDate(PluginCall call) {
        Intent intent = getActivity().getIntent();
        String date = intent == null ? null : intent.getStringExtra(OPEN_DATE);
        if (intent != null) intent.removeExtra(OPEN_DATE);
        JSObject result = new JSObject();
        if (date != null && date.matches("[0-9]{4}-[0-9]{2}-[0-9]{2}")) result.put("date", date);
        call.resolve(result);
    }
}
