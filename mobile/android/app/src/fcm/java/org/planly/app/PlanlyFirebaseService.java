package org.planly.app;

import android.Manifest;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.os.Build;
import androidx.annotation.NonNull;
import androidx.core.app.NotificationCompat;
import androidx.core.app.NotificationManagerCompat;
import androidx.core.content.ContextCompat;
import com.google.firebase.messaging.FirebaseMessagingService;
import com.google.firebase.messaging.RemoteMessage;
import java.util.Map;

public class PlanlyFirebaseService extends FirebaseMessagingService {
    private static final String CHANNEL = "planly_reminders";

    @Override
    public void onMessageReceived(@NonNull RemoteMessage message) {
        Map<String, String> data = message.getData();
        String key = data.get("key");
        String owner = data.get("owner");
        String date = data.get("date");
        String title = data.get("title");
        String body = data.get("body");
        if (key == null || !key.matches("[0-9a-f]{64}") || owner == null || title == null || body == null ||
            date == null || !date.matches("[0-9]{4}-[0-9]{2}-[0-9]{2}")) return;
        long expires;
        try {
            expires = Long.parseLong(data.get("expiresAt"));
        } catch (NumberFormatException ignored) {
            return;
        }
        long now = System.currentTimeMillis() / 1000;
        if (expires <= now) return;

        SharedPreferences prefs = PlanlyPushPlugin.preferences(this);
        if (!prefs.getBoolean(PlanlyPushPlugin.ENABLED, false) ||
            !owner.equals(prefs.getString(PlanlyPushPlugin.OWNER, null))) return;
        NotificationManagerCompat manager = NotificationManagerCompat.from(this);
        if (!manager.areNotificationsEnabled() ||
            (Build.VERSION.SDK_INT >= 33 && ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS)
                != PackageManager.PERMISSION_GRANTED)) return;
        String seenKey = "seen:" + key;
        if (prefs.contains(seenKey)) return;
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationChannel channel = new NotificationChannel(CHANNEL, getString(R.string.reminder_channel), NotificationManager.IMPORTANCE_DEFAULT);
            getSystemService(NotificationManager.class).createNotificationChannel(channel);
        }
        Intent open = new Intent(this, MainActivity.class)
            .setAction("org.planly.app.open." + key)
            .addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP | Intent.FLAG_ACTIVITY_SINGLE_TOP)
            .putExtra(PlanlyPushPlugin.OPEN_DATE, date);
        PendingIntent target = PendingIntent.getActivity(this, 0, open, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        NotificationCompat.Builder notification = new NotificationCompat.Builder(this, CHANNEL)
            .setSmallIcon(R.drawable.ic_reminder)
            .setContentTitle(title)
            .setContentText(body)
            .setContentIntent(target)
            .setOnlyAlertOnce(true)
            .setAutoCancel(true)
            .setVisibility(NotificationCompat.VISIBILITY_PRIVATE);
        try {
            manager.notify(key, 0, notification.build());
        } catch (SecurityException ignored) {
            return; // Permission may be revoked while a message is in flight.
        }
        SharedPreferences.Editor editor = prefs.edit();
        for (Map.Entry<String, ?> entry : prefs.getAll().entrySet()) {
            if (entry.getKey().startsWith("seen:") && entry.getValue() instanceof Long &&
                (Long) entry.getValue() <= now) editor.remove(entry.getKey());
        }
        editor.putLong(seenKey, expires).apply();
    }
}
