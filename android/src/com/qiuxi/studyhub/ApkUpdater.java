package com.qiuxi.studyhub;

import android.app.Activity;
import android.app.AlertDialog;
import android.app.DownloadManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.DialogInterface;
import android.content.SharedPreferences;
import android.content.Intent;
import android.database.Cursor;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;
import android.webkit.CookieManager;
import android.widget.Toast;

import java.io.File;
import java.util.Locale;

/**
 * 应用内更新：网站后台发布新版 APK 后，网页里的下载按钮触发这里，
 * 下载到应用私有目录，完成后直接调起系统安装器覆盖安装。
 */
public class ApkUpdater {
    static final String PREFS = "apk_update";
    static final String FILE = "studyhub-app.apk";
    static final String MIME = "application/vnd.android.package-archive";
    static final String AUTHORITY = "com.qiuxi.studyhub.files";
    private static final String CH = "update";
    private static final int NOTIF_READY = 2201;

    private static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    static boolean isApk(String url, String mimetype) {
        if (MIME.equals(mimetype)) return true;
        String path = Uri.parse(url).getPath();
        return path != null && path.toLowerCase(Locale.US).endsWith(".apk");
    }

    static File apkFile(Context ctx) {
        File dir = ctx.getExternalFilesDir(null);
        return new File(dir != null ? dir : ctx.getFilesDir(), FILE);
    }

    private static void toast(Context ctx, String s) {
        Toast.makeText(ctx, s, Toast.LENGTH_SHORT).show();
    }

    static void download(final Context ctx, String url) {
        SharedPreferences p = prefs(ctx);
        if (p.getBoolean("downloading", false)) {
            toast(ctx, "新版本正在下载中…");
            return;
        }
        try {
            DownloadManager.Request req = new DownloadManager.Request(Uri.parse(url));
            String cookie = CookieManager.getInstance().getCookie(url);
            if (cookie != null) req.addRequestHeader("Cookie", cookie);
            req.setTitle("非正常学习 更新");
            req.setDescription("下载完成后即可直接安装");
            req.setNotificationVisibility(DownloadManager.Request.VISIBILITY_VISIBLE_NOTIFY_COMPLETED);
            req.setDestinationInExternalFilesDir(ctx, null, FILE);
            DownloadManager dm = (DownloadManager) ctx.getSystemService(Context.DOWNLOAD_SERVICE);
            long id = dm.enqueue(req);
            p.edit().putLong("id", id).putBoolean("downloading", true).putBoolean("ready", false).apply();
            toast(ctx, "开始下载新版本…");
        } catch (Exception e) {
            p.edit().putBoolean("downloading", false).apply();
            toast(ctx, "下载失败：" + e.getMessage());
        }
    }

    static void onDownloadDone(Context ctx, long id) {
        SharedPreferences p = prefs(ctx);
        if (p.getLong("id", -1) != id) return;
        p.edit().putBoolean("downloading", false).apply();
        boolean ok = false;
        Cursor c = null;
        try {
            DownloadManager dm = (DownloadManager) ctx.getSystemService(Context.DOWNLOAD_SERVICE);
            c = dm.query(new DownloadManager.Query().setFilterById(id));
            if (c != null && c.moveToFirst()) {
                int col = c.getColumnIndex(DownloadManager.COLUMN_STATUS);
                ok = col >= 0 && c.getInt(col) == DownloadManager.STATUS_SUCCESSFUL;
            }
        } catch (Exception ignored) {
        } finally {
            if (c != null) c.close();
        }
        if (ok && apkFile(ctx).exists()) {
            p.edit().putBoolean("ready", true).apply();
            notify(ctx, "新版本已下载", "点击安装");
        } else {
            notify(ctx, "更新下载失败", "请回到网站重新下载");
        }
    }

    private static void notify(Context ctx, String title, String text) {
        try {
            NotificationManager nm = (NotificationManager) ctx.getSystemService(Context.NOTIFICATION_SERVICE);
            if (Build.VERSION.SDK_INT >= 26) {
                nm.createNotificationChannel(new NotificationChannel(CH, "应用更新", NotificationManager.IMPORTANCE_DEFAULT));
            }
            Notification.Builder b = Build.VERSION.SDK_INT >= 26 ? new Notification.Builder(ctx, CH) : new Notification.Builder(ctx);
            Intent open = new Intent(ctx, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            Notification n = b.setSmallIcon(ctx.getApplicationInfo().icon)
                    .setContentTitle(title)
                    .setContentText(text)
                    .setAutoCancel(true)
                    .setContentIntent(PendingIntent.getActivity(ctx, 20, open, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE))
                    .build();
            nm.notify(NOTIF_READY, n);
        } catch (Exception ignored) {
        }
    }

    /** 回到应用时：新版本已下载好就接着安装（包括从「允许安装未知应用」设置页返回）。 */
    static void resumeInstall(Activity a) {
        if (!prefs(a).getBoolean("ready", false)) return;
        if (!apkFile(a).exists()) {
            prefs(a).edit().putBoolean("ready", false).apply();
            return;
        }
        install(a);
    }

    private static void install(final Activity a) {
        File f = apkFile(a);
        if (!f.exists()) return;
        if (Build.VERSION.SDK_INT >= 26 && !a.getPackageManager().canRequestPackageInstalls()) {
            new AlertDialog.Builder(a)
                    .setTitle("安装更新")
                    .setMessage("安装新版本前，需要在系统设置里允许「非正常学习」安装应用。设置完成后会自动继续安装。")
                    .setPositiveButton("去设置", new DialogInterface.OnClickListener() {
                        @Override
                        public void onClick(DialogInterface dialog, int which) {
                            try {
                                a.startActivity(new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:" + a.getPackageName())));
                            } catch (Exception e) {
                                toast(a, "无法打开系统设置");
                            }
                        }
                    })
                    .setNegativeButton("以后再说", null)
                    .show();
            return;
        }
        Uri uri = new Uri.Builder().scheme("content").authority(AUTHORITY).path("/" + FILE).build();
        Intent i = new Intent(Intent.ACTION_VIEW);
        i.setDataAndType(uri, MIME);
        i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        try {
            a.startActivity(i);
            prefs(a).edit().putBoolean("ready", false).apply();
        } catch (Exception e) {
            toast(a, "无法调起安装器：" + e.getMessage());
        }
    }
}
