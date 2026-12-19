package com.qiuxi.studyhub;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;

/**
 * 开机 / 应用被更新后系统会清掉闹钟：如果番茄钟还在计时，按原结束时间重新登记。
 */
public class BootReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context ctx, Intent intent) {
        if (intent == null) return;
        String action = intent.getAction();
        if (!Intent.ACTION_BOOT_COMPLETED.equals(action) && !Intent.ACTION_MY_PACKAGE_REPLACED.equals(action)) return;
        PomoService.ensureChannels(ctx);
        SharedPreferences p = PomoService.prefs(ctx);
        boolean running = p.getBoolean("running", false);
        // 重启前如果正在响铃，响铃已随进程消失；这里不再补响，只保证计时继续
        p.edit().putBoolean("ringing", false).apply();
        if (running) {
            long endAt = p.getLong("endAt", 0);
            if (endAt > System.currentTimeMillis()) {
                PomoService.scheduleAlarm(ctx, endAt, p.getBoolean("ringOnly", false));
            }
        }
        PomoService.flushPendingRecord(ctx);
    }
}
