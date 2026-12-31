package de.itzdruckt.itzstats.hub;

import android.content.Context;
import android.content.SharedPreferences;
import android.util.Base64;
import java.security.SecureRandom;

final class HubPrefs {
    static SharedPreferences get(Context c) { return c.getSharedPreferences("hub", Context.MODE_PRIVATE); }
    private static String random() {
        byte[] bytes = new byte[32];
        new SecureRandom().nextBytes(bytes);
        return Base64.encodeToString(bytes, Base64.NO_WRAP | Base64.URL_SAFE | Base64.NO_PADDING);
    }
    static synchronized String password(Context c) {
        SharedPreferences p = get(c);
        String existing = p.getString("password", null);
        if (existing != null) return existing;
        String secret = random();
        if (!p.edit().putString("password", secret).commit()) throw new IllegalStateException("Zugang konnte nicht gespeichert werden");
        return secret;
    }
    // Anzeige für andere Geräte im WLAN. Ohne Schlüssel ist sie aus.
    static String lanKey(Context c) { return get(c).getString("lanKey", null); }
    static boolean lan(Context c) { return lanKey(c) != null; }
    static void setLan(Context c, boolean on) {
        if (on) get(c).edit().putString("lanKey", random()).commit(); else get(c).edit().remove("lanKey").commit();
    }
    static boolean enabled(Context c) { return get(c).getBoolean("enabled", false); }
    static void enable(Context c, boolean value) { get(c).edit().putBoolean("enabled", value).apply(); }
}
