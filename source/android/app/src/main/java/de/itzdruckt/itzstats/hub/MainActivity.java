package de.itzdruckt.itzstats.hub;

import android.Manifest;
import android.app.Activity;
import android.content.*;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.net.*;
import android.os.*;
import android.view.*;
import android.webkit.*;
import android.widget.*;
import java.net.*;
import java.util.concurrent.Executors;
import java.util.concurrent.ExecutorService;

public class MainActivity extends Activity {
    private static final String HOME = "http://127.0.0.1:8765/";
    private TextView status, address, hint;
    private Button toggle;
    private WebView web;
    private boolean loaded, resumed;
    private long generation;
    private ValueCallback<Uri[]> picker;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private final ExecutorService probe = Executors.newSingleThreadExecutor();
    private final Runnable tick = new Runnable() {
        public void run() {
            if (!resumed) return;
            refresh();
            ui.postDelayed(this, 2500);
        }
    };
    private int dp(int n) { return (int)(n * getResources().getDisplayMetrics().density + .5f); }
    private TextView label(String name, int size) {
        TextView t = new TextView(this); t.setText(name); t.setTextSize(size); t.setTextColor(Color.WHITE); return t;
    }
    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setBackgroundColor(Color.rgb(13,20,30));
        setContentView(root);
        root.setOnApplyWindowInsetsListener((v, insets) -> {
            if (Build.VERSION.SDK_INT >= 30) {
                android.graphics.Insets bars = insets.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
                v.setPadding(bars.left,bars.top,bars.right,bars.bottom);
            } else v.setPadding(0,0,0,0);
            return insets;
        });
        LinearLayout bar = new LinearLayout(this);
        bar.setOrientation(LinearLayout.VERTICAL); bar.setPadding(dp(16),dp(10),dp(16),dp(6));
        root.addView(bar);
        LinearLayout titleRow = new LinearLayout(this); titleRow.setGravity(Gravity.CENTER_VERTICAL);
        TextView title = label("itzStats Hub", 22); title.setTypeface(null, android.graphics.Typeface.BOLD);
        titleRow.addView(title, new LinearLayout.LayoutParams(0,-2,1));
        toggle = new Button(this); toggle.setAllCaps(false); toggle.setText("Starten");
        titleRow.addView(toggle); bar.addView(titleRow);
        status = label("Tracker gestoppt",14); bar.addView(status);
        address = label("",13); address.setTextColor(0xff9cb7d5); bar.addView(address);
        Switch auto = new Switch(this); auto.setText("Nach Neustart automatisch starten");
        auto.setTextColor(Color.WHITE); auto.setChecked(HubPrefs.get(this).getBoolean("autostart",false));
        auto.setOnCheckedChangeListener((b,v)->HubPrefs.get(this).edit().putBoolean("autostart",v).apply());
        bar.addView(auto);
        hint = label("Starte den Tracker und füge deine Drucker im Dashboard hinzu. Das Display darf ausgeschaltet sein.",14);
        hint.setPadding(0,dp(8),0,dp(8)); bar.addView(hint);
        web = new WebView(this); web.setBackgroundColor(0xff0d141e);
        root.addView(web,new LinearLayout.LayoutParams(-1,0,1));
        web.setVisibility(View.GONE);
        WebSettings settings = web.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setAllowFileAccess(false);
        settings.setAllowContentAccess(true);
        settings.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        settings.setSupportMultipleWindows(false);
        web.setWebViewClient(new WebViewClient() {
            @Override public void onReceivedHttpAuthRequest(WebView view, HttpAuthHandler handler, String host, String realm) {
                if ("127.0.0.1".equals(host) && "itzStats NAS".equals(realm)) handler.proceed("itzstats", HubPrefs.password(MainActivity.this));
                else handler.cancel();
            }
            @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) { return !local(r.getUrl()); }
            @Override public WebResourceResponse shouldInterceptRequest(WebView v, WebResourceRequest r) {
                if (!local(r.getUrl())) return new WebResourceResponse("text/plain","utf-8",new java.io.ByteArrayInputStream(new byte[0]));
                return null;
            }
            @Override public void onReceivedError(WebView v, WebResourceRequest r, WebResourceError e) {
                if (r.isForMainFrame()) { loaded = false; web.setVisibility(View.GONE); }
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback, FileChooserParams params) {
                if (picker != null) picker.onReceiveValue(null);
                picker = callback;
                try { startActivityForResult(params.createIntent(),42); return true; }
                catch (ActivityNotFoundException e) { picker = null; callback.onReceiveValue(null); return true; }
            }
        });
        toggle.setOnClickListener(v -> {
            if (HubPrefs.enabled(this)) {
                HubPrefs.enable(this,false); stopService(new Intent(this,TrackerService.class));
                generation++; loaded=false; web.stopLoading(); web.loadUrl("about:blank"); web.setVisibility(View.GONE);
            } else {
                if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED)
                    requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 7);
                HubPrefs.enable(this,true); startTracker();
            }
            refresh();
        });
        if (HubPrefs.enabled(this)) startTracker();
    }
    private void startTracker() {
        try { startForegroundService(new Intent(this, TrackerService.class)); }
        catch (RuntimeException e) { HubPrefs.enable(this,false); Toast.makeText(this,"Tracker konnte nicht gestartet werden",Toast.LENGTH_LONG).show(); }
    }
    private static boolean local(Uri u) { return "http".equals(u.getScheme()) && "127.0.0.1".equals(u.getHost()) && u.getPort()==8765; }
    private String wifiAddress() {
        ConnectivityManager cm = getSystemService(ConnectivityManager.class);
        if (cm != null) for (Network network : cm.getAllNetworks()) {
            NetworkCapabilities caps = cm.getNetworkCapabilities(network);
            LinkProperties props = cm.getLinkProperties(network);
            if (caps == null || props == null || !caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)) continue;
            for (LinkAddress link : props.getLinkAddresses()) {
                InetAddress ip = link.getAddress();
                if (ip instanceof Inet4Address && ip.isSiteLocalAddress()) return ip.getHostAddress();
            }
        }
        return null;
    }
    private void refresh() {
        boolean enabled = HubPrefs.enabled(this);
        toggle.setText(enabled ? "Stoppen" : "Starten");
        String ip = wifiAddress();
        address.setText(ip == null ? "Kein lokales WLAN erkannt" : "Windows-Verbindung: " + ip + ":8766");
        if (!enabled) {
            status.setText("Tracker gestoppt"); hint.setVisibility(View.VISIBLE);
            hint.setText("Starte den Tracker und füge deine Drucker im Dashboard hinzu. Das Display darf ausgeschaltet sein.");
            web.setVisibility(View.GONE); loaded = false; return;
        }
        if (!loaded) status.setText(TrackerService.status);
        final long id = generation;
        probe.execute(() -> {
            boolean ready = false;
            HttpURLConnection connection = null;
            try {
                connection = (HttpURLConnection)new URL(HOME).openConnection(java.net.Proxy.NO_PROXY);
                connection.setConnectTimeout(700); connection.setReadTimeout(700);
                connection.setInstanceFollowRedirects(false);
                ready = connection.getResponseCode() == 401;
            } catch (Exception ignored) {} finally { if (connection != null) connection.disconnect(); }
            final boolean online = ready;
            ui.post(() -> {
                if (!resumed || id != generation || !HubPrefs.enabled(this)) return;
                if (online) {
                    status.setText("● Tracker erreichbar");
                    status.setTextColor(0xff68da98);
                    hint.setVisibility(View.GONE); web.setVisibility(View.VISIBLE);
                    if (!loaded) { loaded = true; web.loadUrl(HOME); }
                } else {
                    status.setTextColor(0xfff0b968); status.setText(TrackerService.status);
                    hint.setText("Der lokale Tracker wird gestartet. Bitte kurz warten."); hint.setVisibility(View.VISIBLE);
                    loaded=false; web.setVisibility(View.GONE);
                }
            });
        });
    }
    @Override protected void onActivityResult(int request, int result, Intent data) {
        super.onActivityResult(request,result,data);
        if (request==42 && picker!=null) {
            picker.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(result,data)); picker=null;
        }
    }
    @Override protected void onResume() { super.onResume(); resumed=true; ui.removeCallbacks(tick); tick.run(); }
    @Override protected void onPause() { resumed=false; ui.removeCallbacks(tick); super.onPause(); }
    @Override protected void onDestroy() {
        resumed=false; ui.removeCallbacks(tick); probe.shutdownNow();
        if (picker!=null) picker.onReceiveValue(null);
        web.destroy(); super.onDestroy();
    }
}
