package de.itzdruckt.itzstats.hub;

import android.content.Context;
import android.util.Base64;
import org.json.*;
import java.net.*;
import java.io.*;
import java.nio.charset.StandardCharsets;
import java.security.*;
import java.security.cert.X509Certificate;
import javax.net.ssl.*;
import java.util.ArrayList;
import java.util.List;

final class AndroidPair {
    final List<String> hosts;
    final int port;
    final String nonce, pin;
    private AndroidPair(List<String> h,int p,String n,String f){hosts=h;port=p;nonce=n;pin=f;}
    static boolean privateIP(String ip) {
        if (!ip.matches("[0-9]{1,3}(\\.[0-9]{1,3}){3}")) return false;
        String[] parts=ip.split("\\.");int[] n=new int[4];
        for(int i=0;i<4;i++){n[i]=Integer.parseInt(parts[i]);if(n[i]>255)return false;}
        return n[0]==10 || n[0]==172&&n[1]>=16&&n[1]<=31 || n[0]==192&&n[1]==168;
    }
    static AndroidPair parse(String value) throws Exception {
        if(value==null||value.length()>4096||!value.startsWith("itzstats-pair:"))throw new IOException("Kein itzStats-Kopplungscode");
        JSONObject o=new JSONObject(value.substring("itzstats-pair:".length()));
        int port=o.getInt("port");
        String nonce=o.getString("nonce"),pin=o.getString("pin");
        if(o.getInt("v")!=1||port<1024||port>65535||!nonce.matches("[0-9a-f]{64}")||!pin.matches("[0-9a-f]{64}"))throw new IOException("Ungültiger Kopplungscode");
        JSONArray array=o.getJSONArray("hosts");
        if(array.length()<1||array.length()>8)throw new IOException("Ungültige PC-Adresse");
        List<String> hosts=new ArrayList<>();
        for(int i=0;i<array.length();i++){String ip=array.getString(i);if(!privateIP(ip))throw new IOException("Keine private PC-Adresse");hosts.add(ip);}
        return new AndroidPair(hosts,port,nonce,pin);
    }
    static String localCode(Context c,boolean admin) throws Exception {
        HttpURLConnection conn=(HttpURLConnection)new URL("http://127.0.0.1:8765/android/pair-key").openConnection(java.net.Proxy.NO_PROXY);
        try {
            conn.setRequestMethod("POST");conn.setConnectTimeout(2500);conn.setReadTimeout(2500);conn.setInstanceFollowRedirects(false);
            conn.setRequestProperty("Authorization","Basic "+Base64.encodeToString(("itzstats:"+HubPrefs.password(c)).getBytes(StandardCharsets.UTF_8), Base64.NO_WRAP));
            conn.setRequestProperty("X-ItzStats-Android","1");conn.setRequestProperty("X-ItzStats-Access",admin?"admin":"read");
            if(conn.getResponseCode()!=200)throw new IOException("Lokaler Tracker nicht bereit");
            try(InputStream in=conn.getInputStream()){
                ByteArrayOutputStream buf=new ByteArrayOutputStream();byte[] part=new byte[128];int n;
                while((n=in.read(part))!=-1){if(buf.size()+n>256)throw new IOException("Ungültige Antwort");buf.write(part,0,n);}
                String code=buf.toString("UTF-8");
                if(!code.matches("itz[12]\\.[0-9a-f]{64}\\.[0-9a-f]{64}"))throw new IOException("Ungültiger Schlüssel");
                return code;
            }
        }finally{conn.disconnect();}
    }
    private static String hex(byte[] data){
        StringBuilder s=new StringBuilder();for(byte b:data)s.append(String.format(java.util.Locale.ROOT,"%02x",b&255));return s.toString();
    }
    void send(Context c,boolean admin)throws Exception{
        SSLContext ssl=SSLContext.getInstance("TLS");
        X509TrustManager trust=new X509TrustManager(){
            public X509Certificate[] getAcceptedIssuers(){return new X509Certificate[0];}
            public void checkClientTrusted(X509Certificate[] chain,String auth)throws java.security.cert.CertificateException{throw new java.security.cert.CertificateException("Client-Zertifikat nicht erwartet");}
            public void checkServerTrusted(X509Certificate[] chain,String auth)throws java.security.cert.CertificateException{
                try{
                    if(chain==null||chain.length<1)throw new GeneralSecurityException();
                    chain[0].checkValidity();
                    String actual=hex(MessageDigest.getInstance("SHA-256").digest(chain[0].getEncoded()));
                    if(!MessageDigest.isEqual(actual.getBytes(StandardCharsets.US_ASCII),pin.getBytes(StandardCharsets.US_ASCII)))throw new GeneralSecurityException();
                }catch(Exception e){throw new java.security.cert.CertificateException("PC-Zertifikat stimmt nicht überein");}
            }
        };
        ssl.init(null,new TrustManager[]{trust},new SecureRandom());
        String code=localCode(c,admin);
        byte[] body=new JSONObject().put("nonce",nonce).put("code",code).toString().getBytes(StandardCharsets.UTF_8);
        for(String ip:hosts){
            HttpsURLConnection conn=null;
            try{
                conn=(HttpsURLConnection)new URL("https://"+ip+":"+port+"/pair").openConnection(java.net.Proxy.NO_PROXY);
                conn.setSSLSocketFactory(ssl.getSocketFactory());
                conn.setHostnameVerifier((host,session)->ip.equals(host)); // certificate is pinned above
                conn.setConnectTimeout(2500);conn.setReadTimeout(3500);conn.setInstanceFollowRedirects(false);
                conn.setRequestMethod("POST");conn.setDoOutput(true);conn.setRequestProperty("Content-Type","application/json");
                conn.setFixedLengthStreamingMode(body.length);
                try(OutputStream out=conn.getOutputStream()){out.write(body);}
                if(conn.getResponseCode()==204)return;
            }catch(IOException ignored){}finally{if(conn!=null)conn.disconnect();}
        }
        throw new IOException("PC nicht erreichbar. QR-Code erneuern oder Windows-Firewall im privaten Netzwerk prüfen.");
    }
}
