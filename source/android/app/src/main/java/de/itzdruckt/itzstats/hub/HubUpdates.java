package de.itzdruckt.itzstats.hub;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.net.Uri;
import androidx.core.content.FileProvider;
import java.io.*;
import java.net.*;
import java.security.MessageDigest;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.regex.*;
import org.json.JSONObject;

final class HubUpdates {
    static final String MANIFEST="https://raw.githubusercontent.com/Wambo-20/itzstats/main/updates/android.json";
    static final String DOWNLOAD="https://github.com/Wambo-20/itzstats/releases/download/";
    static final Pattern VERSION=Pattern.compile("([0-9]{1,6})\\.([0-9]{1,6})\\.([0-9]{1,6})-beta([0-9]{1,6})");
    private static final long LIMIT=200L*1024*1024;
    private final Activity activity;
    private final ExecutorService worker=Executors.newSingleThreadExecutor();
    private boolean busy;
    HubUpdates(Activity a){activity=a;}
    String version(){
        try{return activity.getPackageManager().getPackageInfo(activity.getPackageName(),0).versionName;}
        catch(PackageManager.NameNotFoundException e){return "Unbekannt";}
    }
    void close(){worker.shutdownNow();}
    private void dialog(String title,String message){
        if(!activity.isFinishing()&&!activity.isDestroyed())
            new AlertDialog.Builder(activity).setTitle(title).setMessage(message).setPositiveButton("OK",null).show();
    }
    static int compare(String a,String b)throws IOException{
        Matcher x=VERSION.matcher(a),y=VERSION.matcher(b);
        if(!x.matches()||!y.matches())throw new IOException("Ungültige Versionsinformation");
        for(int i=1;i<=4;i++){int c=Integer.compare(Integer.parseInt(x.group(i)),Integer.parseInt(y.group(i)));if(c!=0)return c;}
        return 0;
    }
    private static boolean allowed(URL url){
        String host=url.getHost();
        return "https".equals(url.getProtocol())&&url.getUserInfo()==null&&url.getPort()==-1&&
            ("raw.githubusercontent.com".equals(host)||"github.com".equals(host)||"release-assets.githubusercontent.com".equals(host)||"objects.githubusercontent.com".equals(host));
    }
    private static HttpURLConnection connect(URL url)throws IOException{
        for(int i=0;i<5;i++){
            if(!allowed(url))throw new IOException("Unerwartete Download-Adresse");
            HttpURLConnection c=(HttpURLConnection)url.openConnection();
            c.setConnectTimeout(10000);c.setReadTimeout(30000);c.setInstanceFollowRedirects(false);
            c.setRequestProperty("Cache-Control","no-cache");
            int status=c.getResponseCode();
            if(status==200)return c;
            String location=c.getHeaderField("Location");c.disconnect();
            if(status>=300&&status<400&&location!=null){url=new URL(url,location);continue;}
            throw new IOException("Updateinformation nicht verfügbar ("+status+")");
        }
        throw new IOException("Zu viele Weiterleitungen");
    }
    private static JSONObject manifest()throws Exception{
        HttpURLConnection c=connect(new URL(MANIFEST));
        try(InputStream in=c.getInputStream();ByteArrayOutputStream out=new ByteArrayOutputStream()){
            byte[] buf=new byte[4096];int n;while((n=in.read(buf))!=-1){if(out.size()+n>16384)throw new IOException("Updateinformation zu groß");out.write(buf,0,n);}
            return new JSONObject(out.toString("UTF-8"));
        }finally{c.disconnect();}
    }
    void check(){check(true);}
    void autoCheck(){
        long now=System.currentTimeMillis();
        if(now-HubPrefs.get(activity).getLong("updateLastChecked",0)<12L*60*60*1000)return;
        HubPrefs.get(activity).edit().putLong("updateLastChecked",now).apply();
        check(false);
    }
    private void check(boolean manual){
        if(busy)return;busy=true;
        worker.execute(()->{
            try{
                JSONObject m=manifest();
                String latest=m.getString("version"), current=version();
                if(compare(latest,current)<=0){activity.runOnUiThread(()->{busy=false;if(manual)dialog("Softwareupdate","Installiert: "+current+"\nDu verwendest die aktuelle Version.");});return;}
                String file=m.getString("artifact"),digest=m.getString("sha256"),tag=m.getString("tag");
                if(!file.equals("itzStats-Hub-"+latest+".apk")||!tag.equals("android-hub-v"+latest)||!digest.matches("[a-fA-F0-9]{64}"))throw new IOException("Ungültige Updateinformation");
                activity.runOnUiThread(()->{
                    busy=false;if(activity.isFinishing()||activity.isDestroyed())return;
                    new AlertDialog.Builder(activity).setTitle("Update verfügbar")
                    .setMessage("Installiert: "+current+"\nVerfügbar: "+latest+"\nDas APK wird anhand der veröffentlichten SHA256-Prüfsumme geprüft. Beende laufende Drucke und exportiere deine Statistik vor der Installation. Bei einer Testsignatur kann eine parallele Installation nötig sein. Die alte App und ihre Daten nicht löschen.")
                    .setNegativeButton("Später",null)
                    .setPositiveButton("APK herunterladen",(d,w)->download(tag,file,digest)).show();
                });
            }catch(Exception e){activity.runOnUiThread(()->{busy=false;if(manual)dialog("Updateprüfung fehlgeschlagen","Die veröffentlichte Version konnte nicht geprüft werden. Bitte später erneut versuchen.");});}
        });
    }
    private void download(String tag,String file,String digest){
        if(busy)return;busy=true;
        worker.execute(()->{
            File temp=null;
            try{
                File dir=new File(activity.getCacheDir(),"updates");if(!dir.isDirectory()&&!dir.mkdirs())throw new IOException("Downloadordner fehlt");
                temp=File.createTempFile("update-",".tmp",dir);
                HttpURLConnection c=connect(new URL(DOWNLOAD+tag+"/"+file));
                MessageDigest hash=MessageDigest.getInstance("SHA-256");long total=0;
                try(InputStream in=c.getInputStream();FileOutputStream out=new FileOutputStream(temp)){
                    byte[] buf=new byte[65536];int n;while((n=in.read(buf))!=-1){
                        total+=n;if(total>LIMIT)throw new IOException("APK zu groß");
                        hash.update(buf,0,n);out.write(buf,0,n);
                    }
                    out.getFD().sync();
                }finally{c.disconnect();}
                StringBuilder hex=new StringBuilder();for(byte b:hash.digest())hex.append(String.format(java.util.Locale.ROOT,"%02x",b&255));
                if(total==0||!digest.equalsIgnoreCase(hex.toString()))throw new IOException("Prüfsumme stimmt nicht");
                File apk=new File(dir,file);if(apk.exists()&&!apk.delete())throw new IOException("Datei belegt");
                if(!temp.renameTo(apk))throw new IOException("APK konnte nicht gespeichert werden");
                final File result=apk;
                activity.runOnUiThread(()->{
                    busy=false;if(activity.isFinishing()||activity.isDestroyed())return;
                    new AlertDialog.Builder(activity).setTitle("APK geprüft")
                    .setMessage("SHA256 stimmt. Die Installation wird Android übergeben. Schließe laufende Drucke ab und sichere deine Statistik. Die alte App bei einer parallelen Testversion nicht löschen.")
                    .setNegativeButton("Später",null).setPositiveButton("Systeminstaller öffnen",(d,w)->install(result)).show();
                });
            }catch(Exception e){if(temp!=null)temp.delete();activity.runOnUiThread(()->{busy=false;dialog("Download fehlgeschlagen","Das APK wurde nicht installiert. "+e.getMessage());});}
        });
    }
    private void install(File apk){
        try{
            PackageManager pm=activity.getPackageManager();
            PackageInfo incoming=pm.getPackageArchiveInfo(apk.getAbsolutePath(),PackageManager.GET_SIGNATURES);
            if(incoming==null)throw new IOException("APK nicht lesbar");
            PackageInfo existing=pm.getPackageInfo(activity.getPackageName(),PackageManager.GET_SIGNATURES);
            if(incoming.packageName.equals(existing.packageName)&&!java.util.Arrays.equals(incoming.signatures,existing.signatures)){
                dialog("Signatur stimmt nicht","Diese Testversion kann die installierte App nicht ersetzen. Bestehende Daten nicht löschen. Nutze eine kompatible Version oder den beschriebenen Statistiktransfer.");
                return;
            }
            Uri uri=FileProvider.getUriForFile(activity,activity.getPackageName()+".updates",apk);
            Intent intent=new Intent(Intent.ACTION_VIEW).setDataAndType(uri,"application/vnd.android.package-archive").addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
            activity.startActivity(intent);
        }catch(Exception e){dialog("Installation nicht möglich","Android hat den Installer nicht geöffnet. Prüfe, ob die Installation dieser APK aus itzStats zugelassen ist. Vorhandene Daten bleiben unverändert.");}
    }
}
