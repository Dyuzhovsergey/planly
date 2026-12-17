package org.planly.app;

import android.content.Context;
import com.google.firebase.FirebaseApp;
import com.google.firebase.messaging.FirebaseMessaging;
import java.util.function.Consumer;

final class PushTransport {
    private PushTransport() {}

    static boolean available(Context context) { return !FirebaseApp.getApps(context).isEmpty(); }

    static void token(Consumer<String> complete, Runnable failed) {
        FirebaseMessaging.getInstance().getToken().addOnCompleteListener(result -> {
            if (result.isSuccessful() && result.getResult() != null) complete.accept(result.getResult());
            else failed.run();
        });
    }
}
