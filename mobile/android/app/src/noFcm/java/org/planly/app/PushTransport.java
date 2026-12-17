package org.planly.app;

import android.content.Context;
import java.util.function.Consumer;

final class PushTransport {
    private PushTransport() {}

    static boolean available(Context context) { return false; }
    static void token(Consumer<String> complete, Runnable failed) { failed.run(); }
}
