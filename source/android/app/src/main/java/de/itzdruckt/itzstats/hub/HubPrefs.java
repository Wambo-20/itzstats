package de.itzdruckt.itzstats.hub;

import android.content.Context;
import android.content.SharedPreferences;
import android.util.Base64;
import java.security.SecureRandom;

final class HubPrefs {
    static SharedPreferences get(Context c) { return c.getSharedPreferences("hub", Context.MODE_PRIVATE); }
    static synchronized String password(Context c) {
        SharedPreferences p = get(c);
        String existing = p.getString("password", null);
        if (existing != null) return existing;
        byte[] bytes = new byte[32];
        new SecureRandom().nextBytes(bytes);
        String secret = Base64.encodeToString(bytes, Base64.NO_WRAP | Base64.URL_SAFE);
        if (!p.edit().putString("password", secret).commit()) throw new IllegalStateException("Zugang konnte nicht gespeichert werden");
        return secret;
    }
    static boolean enabled(Context c) { return get(c).getBoolean("enabled", false); }
    static void enable(Context c, boolean value) { get(c).edit().putBoolean("enabled", value).apply(); }
}
