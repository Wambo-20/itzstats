package de.itzdruckt.itzstats.hub;

import android.Manifest;
import android.app.Activity;
import android.content.*;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.os.Environment;
import android.provider.MediaStore;
import android.util.Base64;
import android.webkit.JavascriptInterface;
import java.io.*;

/** Nimmt Dateien an, die die Seite selbst erzeugt (Storybilder, Diagnose). Die WebView kann sie nicht herunterladen. */
final class PageFiles {
    private static final int MAX = 32 * 1024 * 1024;
    private final Activity app;
    PageFiles(Activity app) { this.app = app; }

    /** Antwort ist der Text für die Seite. Bilder landen in der Galerie, alles andere geht über das Teilen-Menü. */
    @JavascriptInterface public String file(String data, String name, String type, boolean share) {
        try {
            if (data == null || data.length() > MAX / 3 * 4) throw new IOException("zu groß");
            byte[] bytes = Base64.decode(data, Base64.DEFAULT);
            String clean = name == null ? "" : name.replaceAll("[^A-Za-z0-9ÄÖÜäöüß._-]", "-");
            if (clean.isEmpty() || clean.startsWith(".") || clean.length() > 120) clean = "itzStats-Datei";
            boolean image = "image/png".equals(type);
            if (image && !share) return save(bytes, clean);
            share(bytes, clean, image ? "image/png" : "application/octet-stream");
            return "";
        } catch (Exception e) {
            return share ? "Teilen hat nicht geklappt. Bitte erneut versuchen." : "Speichern fehlgeschlagen. Bitte erneut versuchen.";
        }
    }
    private String save(byte[] bytes, String name) throws IOException {
        ContentResolver store = app.getContentResolver();
        ContentValues v = new ContentValues();
        v.put(MediaStore.Images.Media.DISPLAY_NAME, name);
        v.put(MediaStore.Images.Media.MIME_TYPE, "image/png");
        if (Build.VERSION.SDK_INT >= 29) {
            v.put(MediaStore.Images.Media.RELATIVE_PATH, Environment.DIRECTORY_PICTURES + "/itzStats");
            v.put(MediaStore.Images.Media.IS_PENDING, 1);
        } else if (app.checkSelfPermission(Manifest.permission.WRITE_EXTERNAL_STORAGE) != PackageManager.PERMISSION_GRANTED) {
            app.runOnUiThread(() -> app.requestPermissions(new String[]{Manifest.permission.WRITE_EXTERNAL_STORAGE}, 8));
            return "Erlaube den Zugriff auf Bilder und tippe dann noch einmal auf Speichern.";
        }
        Uri target = store.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, v);
        if (target == null) throw new IOException("Galerie nicht verfügbar");
        try (OutputStream out = store.openOutputStream(target, "w")) {
            if (out == null) throw new IOException("Galerie nicht verfügbar");
            out.write(bytes);
        } catch (IOException | RuntimeException e) {
            store.delete(target, null, null);
            throw e;
        }
        if (Build.VERSION.SDK_INT >= 29) {
            v.clear(); v.put(MediaStore.Images.Media.IS_PENDING, 0); store.update(target, v, null, null);
            return "In der Galerie gespeichert, Album itzStats.";
        }
        return "In der Galerie gespeichert.";
    }
    private void share(byte[] bytes, String name, String type) throws IOException {
        File dir = new File(app.getCacheDir(), "shared");
        if (!dir.isDirectory() && !dir.mkdirs()) throw new IOException("Kein Platz");
        // Nur alte Dateien entfernen: Eine gerade geteilte liest die andere App vielleicht noch.
        File[] old = dir.listFiles();
        if (old != null) for (File f : old) if (System.currentTimeMillis() - f.lastModified() > 86400000L) f.delete();
        File file = new File(dir, name);
        try (OutputStream out = new FileOutputStream(file)) { out.write(bytes); }
        Uri uri = androidx.core.content.FileProvider.getUriForFile(app, app.getPackageName() + ".updates", file);
        Intent send = new Intent(Intent.ACTION_SEND).setType(type).putExtra(Intent.EXTRA_STREAM, uri).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        send.setClipData(ClipData.newRawUri(name, uri));
        app.runOnUiThread(() -> app.startActivity(Intent.createChooser(send, "Teilen").addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)));
    }
}
