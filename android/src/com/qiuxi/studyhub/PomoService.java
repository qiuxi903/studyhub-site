package com.qiuxi.studyhub;

import android.app.AlarmManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.ServiceInfo;
import android.graphics.drawable.Icon;
import android.media.AudioAttributes;
import android.media.AudioManager;
import android.media.MediaPlayer;
import android.media.RingtoneManager;
import android.net.Uri;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.PowerManager;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.webkit.CookieManager;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.Locale;
import java.util.TimeZone;

/**
 * 原生番茄钟：前台服务负责计时与常驻通知，结束时间点交给系统精确闹钟。
 * 手机熄屏或网页被冻结后，到点仍会像闹钟一样循环响铃 + 震动，并在锁屏上弹出全屏提醒。
 * <p>
 * 与网页的分工：网页负责「开始 / 暂停」，原生负责「到点」。
 * 网页可见时由网页自己结算并上报；网页熄屏、被冻结或已关闭时由原生结算，
 * 把事件写进待处理槽（网页回来后取走），并带着 WebView 的会话 Cookie 直接上报专注记录。
 */
public class PomoService extends Service {
    static final String SERVER_URL = "__DEFAULT_URL__";

    static final String PREFS = "pomo";
    static final String ACTION_START = "com.qiuxi.studyhub.pomo.START";
    static final String ACTION_PAUSE = "com.qiuxi.studyhub.pomo.PAUSE";
    static final String ACTION_STOP = "com.qiuxi.studyhub.pomo.STOP";
    static final String ACTION_FIRE = "com.qiuxi.studyhub.pomo.FIRE";
    static final String ACTION_DISMISS = "com.qiuxi.studyhub.pomo.DISMISS";
    static final String ACTION_SNOOZE = "com.qiuxi.studyhub.pomo.SNOOZE";
    /** 有新事件待网页取走：通知 MainActivity 让网页调用 window.__shPomoPump() */
    static final String EVENT_NOTIFY = "com.qiuxi.studyhub.pomo.NOTIFY";
    /** 响铃已停止：通知全屏响铃页关闭 */
    static final String EVENT_CLOSED = "com.qiuxi.studyhub.pomo.CLOSED";
    static final String EXTRA_MODE = "mode";
    static final String EXTRA_TOTAL = "total";
    static final String EXTRA_LEFT = "left";
    static final String EXTRA_RING_ONLY = "ringOnly";
    static final String CH_RUN = "pomo";
    static final String CH_ALARM = "pomo_alarm";
    static final int NOTIF_RUN = 2101;
    static final int ALARM_REQ = 2103;
    static final long SNOOZE_MS = 5 * 60 * 1000L;
    // 响铃最长持续 2 分钟，之后保持通知与全屏提醒页等待用户处理
    private static final long RING_LIMIT_MS = 2 * 60 * 1000L;
    private static final long[] VIB_PATTERN = {0, 700, 400, 700, 400, 1200};

    private final Handler handler = new Handler(Looper.getMainLooper());
    private final Runnable tick = new Runnable() {
        @Override
        public void run() {
            onTick();
        }
    };
    private final Runnable ringTimeout = new Runnable() {
        @Override
        public void run() {
            if (ringing) stopRing();
        }
    };
    private MediaPlayer player;
    private Vibrator vibrator;
    private PowerManager.WakeLock wakeLock;
    private boolean ringing = false;
    private boolean isForeground = false;
    private int savedAlarmVolume = -1;

    static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(PREFS, MODE_PRIVATE);
    }

    static String label(String mode) {
        if ("focus".equals(mode)) return "专注中";
        if ("long".equals(mode)) return "长休息中";
        return "休息中";
    }

    static String title(String mode, boolean ringOnly) {
        if (ringOnly) return "时间到了";
        return "focus".equals(mode) ? "专注完成" : "休息结束";
    }

    static String fmt(long sec) {
        long m = sec / 60;
        long s = sec % 60;
        return (m < 10 ? "0" : "") + m + ":" + (s < 10 ? "0" : "") + s;
    }

    static long leftNow(Context c) {
        long left = (prefs(c).getLong("endAt", 0) - System.currentTimeMillis()) / 1000L;
        return Math.max(0, left);
    }

    /** 给网页桥接用的状态快照。 */
    static String stateJson(Context c) {
        SharedPreferences p = prefs(c);
        boolean running = p.getBoolean("running", false);
        JSONObject o = new JSONObject();
        try {
            o.put("running", running);
            o.put("ringing", p.getBoolean("ringing", false));
            o.put("mode", p.getString("mode", "focus"));
            o.put("total", p.getInt("total", 0));
            o.put("left", running ? leftNow(c) : 0);
            o.put("endAt", running ? p.getLong("endAt", 0) : 0);
            o.put("startedAt", running ? p.getLong("startedAt", 0) : 0);
        } catch (Exception ignored) {
        }
        return o.toString();
    }

    static void send(Context c, String action) {
        send(c, action, null, 0, 0);
    }

    /** 网页自己结束当前阶段（走完 / 跳过）：只停止原生计时与响铃，不产生事件。 */
    static void stopFromWeb(Context c) {
        Intent i = new Intent(c, PomoService.class).setAction(ACTION_STOP).putExtra("web", true);
        try {
            c.startService(i);
        } catch (Exception ignored) {
        }
    }

    static void send(Context c, String action, String mode, int total, int left) {
        Intent i = new Intent(c, PomoService.class).setAction(action);
        if (mode != null) {
            i.putExtra(EXTRA_MODE, mode).putExtra(EXTRA_TOTAL, total).putExtra(EXTRA_LEFT, left);
        }
        try {
            c.startService(i);
        } catch (Exception ignored) {
            // 应用退到后台后系统可能拒绝启动服务：计时仍由已注册的系统闹钟兜底
        }
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        if (intent == null) {
            stopSelf();
            return START_NOT_STICKY;
        }
        ensureChannels(this);
        String action = intent.getAction();
        if (ACTION_START.equals(action)) {
            start(intent);
        } else if (ACTION_FIRE.equals(action)) {
            // 由系统闹钟拉起时走的是 startForegroundService，必须先进入前台
            boolean entered = false;
            if (!isForeground) {
                enterForeground(runningText());
                entered = true;
            }
            if (ringing) {
                // 本服务已在响铃：系统闹钟与自己的计时同时到点，忽略这一次
            } else if (alreadyFired()) {
                // 这一阶段已结算过（响铃结束后又来了一次闹钟、或响铃页重建时的兜底拉起）：不重复响铃和上报
                if (entered) {
                    exitForeground();
                    stopSelf();
                }
            } else {
                fire(intent.getBooleanExtra(EXTRA_RING_ONLY, false));
            }
        } else if (ACTION_SNOOZE.equals(action)) {
            if (!isForeground) enterForeground("稍后提醒");
            snooze();
        } else if (ACTION_PAUSE.equals(action)) {
            pause();
        } else if (ACTION_DISMISS.equals(action)) {
            dismiss();
        } else if (ACTION_STOP.equals(action)) {
            stopAll(intent.getBooleanExtra("web", false));
        }
        return START_NOT_STICKY;
    }

    // ---- 计时 ----

    private void start(Intent intent) {
        handler.removeCallbacks(tick);
        stopRing();
        closeAlarmPage();
        String mode = intent.getStringExtra(EXTRA_MODE);
        int total = intent.getIntExtra(EXTRA_TOTAL, 0);
        int left = intent.getIntExtra(EXTRA_LEFT, 0);
        if (left <= 0) left = total;
        if (total <= 0 || left <= 0 || mode == null) {
            stopAll(true);
            return;
        }
        long now = System.currentTimeMillis();
        long endAt = now + left * 1000L;
        prefs(this).edit()
                .putString("mode", mode)
                .putInt("total", total)
                .putLong("endAt", endAt)
                .putLong("startedAt", now - (total - left) * 1000L)
                .putBoolean("running", true)
                .putBoolean("ringing", false)
                .putBoolean("ringOnly", false)
                .apply();
        enterForeground(runningText());
        scheduleAlarm(this, endAt, false);
        handler.postDelayed(tick, 1000);
        // 上一次因断网没上报成功的专注记录，趁现在补报
        flushPendingRecord(this);
    }

    private void onTick() {
        SharedPreferences p = prefs(this);
        if (ringing || !p.getBoolean("running", false)) return;
        long left = leftNow(this);
        if (left <= 0) {
            fire(p.getBoolean("ringOnly", false));
            return;
        }
        // 通知上的倒计时每 5 秒刷新一次，省电也不闪
        if (left % 5 == 0) {
            NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
            nm.notify(NOTIF_RUN, runningNotification(runningText()));
        }
        handler.postDelayed(tick, 1000);
    }

    private String runningText() {
        SharedPreferences p = prefs(this);
        String head = p.getBoolean("ringOnly", false) ? "稍后提醒" : label(p.getString("mode", "focus"));
        return head + " · " + fmt(leftNow(this));
    }

    private void pause() {
        handler.removeCallbacks(tick);
        stopRing();
        cancelAlarm(this);
        prefs(this).edit().putBoolean("running", false).putBoolean("ringing", false).apply();
        exitForeground();
        stopSelf();
    }

    /** fromWeb=true：网页自己走完 / 跳过了这一阶段（网页状态已同步，不需要再发事件）。 */
    private void stopAll(boolean fromWeb) {
        handler.removeCallbacks(tick);
        stopRing();
        cancelAlarm(this);
        boolean wasRunning = prefs(this).getBoolean("running", false);
        long endAt = prefs(this).getLong("endAt", 0);
        prefs(this).edit().putBoolean("running", false).putBoolean("ringing", false).apply();
        if (wasRunning && !fromWeb) {
            // 用户在通知栏点了「结束」：告诉网页这一阶段已被终止
            JSONObject ev = new JSONObject();
            try {
                ev.put("event", "stop").put("endAt", endAt);
            } catch (Exception ignored) {
            }
            pushEvent(ev);
        }
        closeAlarmPage();
        exitForeground();
        stopSelf();
    }

    private void exitForeground() {
        if (isForeground) {
            stopForeground(true);
            isForeground = false;
        }
    }

    // ---- 到点：结算 + 响铃 ----

    /** 当前结束时间点是否已经结算过（firedEndAt 在重启后依然有效）。 */
    private boolean alreadyFired() {
        SharedPreferences p = prefs(this);
        return p.getLong("firedEndAt", -1) == p.getLong("endAt", -2);
    }

    private void fire(boolean ringOnly) {
        if (ringing || alreadyFired()) return;
        handler.removeCallbacks(tick);
        SharedPreferences p = prefs(this);
        String mode = p.getString("mode", "focus");
        long startedAt = p.getLong("startedAt", 0);
        long endAt = p.getLong("endAt", System.currentTimeMillis());
        p.edit().putBoolean("running", false).putBoolean("ringing", true).putBoolean("ringOnly", ringOnly)
                .putLong("firedEndAt", endAt).apply();
        if (!ringOnly) {
            // 网页可见时由网页自己记录；网页熄屏 / 被关闭时由原生上报（owner 标明归属，两边不会重复记）
            boolean nativeOwner = !MainActivity.isPageResumed();
            JSONObject ev = new JSONObject();
            try {
                ev.put("event", "finish").put(EXTRA_MODE, mode).put("endAt", endAt)
                        .put("startedAt", startedAt).put("owner", nativeOwner ? "native" : "web");
            } catch (Exception ignored) {
            }
            pushEvent(ev);
            if (nativeOwner && "focus".equals(mode)) {
                recordAsync(mode, startedAt, endAt);
            }
        }
        startRing();
        showAlarmNotification(mode, ringOnly);
    }

    private void dismiss() {
        handler.removeCallbacks(tick);
        stopRing();
        cancelAlarm(this);
        prefs(this).edit().putBoolean("running", false).putBoolean("ringing", false).apply();
        JSONObject ev = new JSONObject();
        try {
            ev.put("event", "dismiss");
        } catch (Exception ignored) {
        }
        pushEvent(ev);
        closeAlarmPage();
        exitForeground();
        stopSelf();
    }

    private void snooze() {
        handler.removeCallbacks(tick);
        stopRing();
        long endAt = System.currentTimeMillis() + SNOOZE_MS;
        prefs(this).edit()
                .putBoolean("running", true).putBoolean("ringing", false).putBoolean("ringOnly", true)
                .putString("mode", "remind")
                .putLong("endAt", endAt)
                .apply();
        closeAlarmPage();
        // 把响铃通知换成新的倒计时通知
        NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        nm.cancel(NOTIF_RUN);
        isForeground = false;
        enterForeground("稍后提醒 · " + fmt(SNOOZE_MS / 1000));
        scheduleAlarm(this, endAt, true);
        handler.postDelayed(tick, 1000);
    }

    private void startRing() {
        ringing = true;
        PowerManager pm = (PowerManager) getSystemService(POWER_SERVICE);
        if (wakeLock == null) wakeLock = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "studyhub:pomoAlarm");
        if (!wakeLock.isHeld()) wakeLock.acquire(RING_LIMIT_MS + 60 * 1000L);
        try {
            // 像闹钟一样：响铃期间把闹钟音量拉到最大，结束后还原
            AudioManager am = (AudioManager) getSystemService(AUDIO_SERVICE);
            savedAlarmVolume = am.getStreamVolume(AudioManager.STREAM_ALARM);
            am.setStreamVolume(AudioManager.STREAM_ALARM, am.getStreamMaxVolume(AudioManager.STREAM_ALARM), 0);
            Uri uri = RingtoneManager.getActualDefaultRingtoneUri(this, RingtoneManager.TYPE_ALARM);
            if (uri == null) uri = RingtoneManager.getActualDefaultRingtoneUri(this, RingtoneManager.TYPE_RINGTONE);
            if (uri == null) uri = RingtoneManager.getDefaultUri(RingtoneManager.TYPE_ALARM);
            if (uri != null) {
                player = new MediaPlayer();
                player.setAudioAttributes(new AudioAttributes.Builder()
                        .setUsage(AudioAttributes.USAGE_ALARM).setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION).build());
                player.setDataSource(this, uri);
                player.setLooping(true);
                player.prepare();
                player.start();
            }
        } catch (Exception e) {
            player = null;
        }
        vibrator = (Vibrator) getSystemService(VIBRATOR_SERVICE);
        if (vibrator != null && vibrator.hasVibrator()) {
            if (Build.VERSION.SDK_INT >= 26) vibrator.vibrate(VibrationEffect.createWaveform(VIB_PATTERN, 0));
            else vibrator.vibrate(VIB_PATTERN, 0);
        }
        handler.removeCallbacks(ringTimeout);
        handler.postDelayed(ringTimeout, RING_LIMIT_MS);
    }

    private void stopRing() {
        ringing = false;
        handler.removeCallbacks(ringTimeout);
        try {
            if (player != null) {
                player.stop();
                player.release();
            }
        } catch (Exception ignored) {
        }
        player = null;
        if (vibrator != null) vibrator.cancel();
        vibrator = null;
        if (wakeLock != null && wakeLock.isHeld()) wakeLock.release();
        if (savedAlarmVolume >= 0) {
            try {
                AudioManager am = (AudioManager) getSystemService(AUDIO_SERVICE);
                am.setStreamVolume(AudioManager.STREAM_ALARM, savedAlarmVolume, 0);
            } catch (Exception ignored) {
            }
            savedAlarmVolume = -1;
        }
    }

    private void closeAlarmPage() {
        sendBroadcast(new Intent(EVENT_CLOSED).setPackage(getPackageName()));
    }

    // ---- 通知 / 闹钟 ----

    private void enterForeground(String text) {
        Notification n = runningNotification(text);
        if (Build.VERSION.SDK_INT >= 34) startForeground(NOTIF_RUN, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE);
        else startForeground(NOTIF_RUN, n);
        isForeground = true;
    }

    private PendingIntent launchIntent() {
        Intent i = new Intent(this, MainActivity.class).addFlags(
                Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP);
        return PendingIntent.getActivity(this, 0, i, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
    }

    private PendingIntent serviceIntent(String action) {
        return PendingIntent.getService(this, action.hashCode(), new Intent(this, PomoService.class).setAction(action),
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
    }

    private Notification.Builder base(String channel) {
        return Build.VERSION.SDK_INT >= 26 ? new Notification.Builder(this, channel) : new Notification.Builder(this);
    }

    private Notification runningNotification(String text) {
        return base(CH_RUN)
                .setSmallIcon(getApplicationInfo().icon)
                .setContentTitle("番茄钟")
                .setContentText(text)
                .setOngoing(true)
                .setOnlyAlertOnce(true)
                .setShowWhen(false)
                .setCategory(Notification.CATEGORY_STOPWATCH)
                .setContentIntent(launchIntent())
                .addAction(new Notification.Action.Builder((Icon) null, "结束", serviceIntent(ACTION_STOP)).build())
                .build();
    }

    private void showAlarmNotification(String mode, boolean ringOnly) {
        String text;
        if (ringOnly) text = "回来看看要不要继续吧";
        else if ("focus".equals(mode)) text = "这一轮专注完成，去休息一下";
        else text = "准备好开始下一个番茄钟";
        Intent full = new Intent(this, PomoAlarmActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        Notification n = base(CH_ALARM)
                .setSmallIcon(getApplicationInfo().icon)
                .setContentTitle(title(mode, ringOnly))
                .setContentText(text)
                .setOngoing(true)
                .setCategory(Notification.CATEGORY_ALARM)
                .setPriority(Notification.PRIORITY_MAX)
                .setContentIntent(launchIntent())
                .addAction(new Notification.Action.Builder((Icon) null, "我知道了", serviceIntent(ACTION_DISMISS)).build())
                .addAction(new Notification.Action.Builder((Icon) null, "5 分钟后再提醒", serviceIntent(ACTION_SNOOZE)).build())
                .setFullScreenIntent(PendingIntent.getActivity(this, 1, full,
                        PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE), true)
                .build();
        // 复用计时通知的 id，直接把倒计时通知替换成响铃通知
        if (Build.VERSION.SDK_INT >= 34) startForeground(NOTIF_RUN, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE);
        else startForeground(NOTIF_RUN, n);
        isForeground = true;
    }

    static void ensureChannels(Context c) {
        if (Build.VERSION.SDK_INT < 26) return;
        NotificationManager nm = (NotificationManager) c.getSystemService(NOTIFICATION_SERVICE);
        // 提示音由 MediaPlayer 在闹钟音量下循环播放，通道自身不发声，避免系统再响一声
        NotificationChannel run = new NotificationChannel(CH_RUN, "番茄钟计时", NotificationManager.IMPORTANCE_LOW);
        run.setShowBadge(false);
        run.setSound(null, null);
        NotificationChannel alarm = new NotificationChannel(CH_ALARM, "番茄钟提醒", NotificationManager.IMPORTANCE_HIGH);
        alarm.setSound(null, null);
        alarm.enableVibration(false);
        alarm.setLockscreenVisibility(Notification.VISIBILITY_PUBLIC);
        nm.createNotificationChannel(run);
        nm.createNotificationChannel(alarm);
    }

    private static PendingIntent alarmIntent(Context c, boolean ringOnly) {
        Intent i = new Intent(c, PomoReceiver.class).setAction(ACTION_FIRE).putExtra(EXTRA_RING_ONLY, ringOnly);
        return PendingIntent.getBroadcast(c, ALARM_REQ, i, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
    }

    /** 在 endAt 这个时刻精确触发（熄屏下也准时）；系统不允许精确闹钟时退化为近似闹钟。 */
    static void scheduleAlarm(Context c, long endAt, boolean ringOnly) {
        AlarmManager am = (AlarmManager) c.getSystemService(ALARM_SERVICE);
        if (am == null) return;
        long at = Math.max(endAt, System.currentTimeMillis() + 1000);
        PendingIntent pi = alarmIntent(c, ringOnly);
        boolean exact = Build.VERSION.SDK_INT < 31 || am.canScheduleExactAlarms();
        if (exact) am.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, pi);
        else am.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, pi);
    }

    static void cancelAlarm(Context c) {
        AlarmManager am = (AlarmManager) c.getSystemService(ALARM_SERVICE);
        if (am != null) am.cancel(alarmIntent(c, false));
    }

    // ---- 与网页通信 / 上报记录 ----

    /** 把事件追加到待处理队列（网页下次回来时整批取走），并通知前台的网页立刻来取。 */
    private void pushEvent(JSONObject ev) {
        try {
            ev.put("at", System.currentTimeMillis());
        } catch (Exception ignored) {
        }
        SharedPreferences p = prefs(this);
        JSONArray list = new JSONArray();
        String raw = p.getString("pendingEvents", "");
        try {
            if (raw != null && !raw.isEmpty()) list = new JSONArray(raw);
        } catch (Exception ignored) {
        }
        list.put(ev);
        // 只保留最近 10 条，避免长期不打开网页时无限堆积
        while (list.length() > 10) list.remove(0);
        p.edit().putString("pendingEvents", list.toString()).apply();
        sendBroadcast(new Intent(EVENT_NOTIFY).setPackage(getPackageName()));
    }

    /** 网页取走全部待处理事件（取走即清除）；没有则返回空数组。 */
    static String takeEvent(Context c) {
        SharedPreferences p = prefs(c);
        String raw = p.getString("pendingEvents", "");
        if (raw == null || raw.isEmpty()) return "[]";
        p.edit().remove("pendingEvents").apply();
        return raw;
    }

    private void recordAsync(final String mode, final long startedAt, final long endAt) {
        new Thread(new Runnable() {
            @Override
            public void run() {
                record(PomoService.this, mode, startedAt, endAt);
            }
        }).start();
    }

    private static String iso(long ms) {
        SimpleDateFormat f = new SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'", Locale.US);
        f.setTimeZone(TimeZone.getTimeZone("UTC"));
        return f.format(new Date(ms));
    }

    /** 上报一条专注记录；失败时留在待补报槽，下次开始番茄钟时重试。 */
    private static boolean record(Context ctx, String mode, long startedAt, long endedAt) {
        long minutes = Math.round((endedAt - startedAt) / 60000.0);
        if (!"focus".equals(mode) || minutes < 1) return true;
        JSONObject o = new JSONObject();
        try {
            o.put("minutes", minutes).put("startedAt", iso(startedAt)).put("endedAt", iso(endedAt)).put("source", "app");
        } catch (Exception e) {
            return true;
        }
        boolean ok = post(ctx, o);
        if (!ok) prefs(ctx).edit().putString("pendingRecord", o.toString()).apply();
        return ok;
    }

    /** 重试之前没上报成功的专注记录（开机、更新、开始新番茄钟时调用）。 */
    static void flushPendingRecord(final Context ctx) {
        new Thread(new Runnable() {
            @Override
            public void run() {
                SharedPreferences p = prefs(ctx);
                String raw = p.getString("pendingRecord", "");
                if (raw == null || raw.isEmpty()) return;
                try {
                    JSONObject o = new JSONObject(raw);
                    if (post(ctx, o)) p.edit().remove("pendingRecord").apply();
                } catch (Exception ignored) {
                    p.edit().remove("pendingRecord").apply();
                }
            }
        }).start();
    }

    private static boolean post(Context ctx, JSONObject o) {
        HttpURLConnection conn = null;
        try {
            String cookie = CookieManager.getInstance().getCookie(SERVER_URL);
            if (cookie == null || !cookie.contains("sh_session")) return true; // 未登录：本就不记录
            byte[] body = o.toString().getBytes("UTF-8");
            conn = (HttpURLConnection) new URL(SERVER_URL + "api/me/pomodoro").openConnection();
            conn.setConnectTimeout(10000);
            conn.setReadTimeout(10000);
            conn.setRequestMethod("POST");
            conn.setDoOutput(true);
            conn.setRequestProperty("Content-Type", "application/json");
            conn.setRequestProperty("Cookie", cookie);
            conn.setRequestProperty("User-Agent", "StudyHubApp/1.1.0");
            OutputStream os = conn.getOutputStream();
            os.write(body);
            os.close();
            return conn.getResponseCode() == 200;
        } catch (Exception e) {
            return false;
        } finally {
            if (conn != null) conn.disconnect();
        }
    }
}
