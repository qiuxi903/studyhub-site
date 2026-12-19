package com.qiuxi.studyhub;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;

/**
 * 系统精确闹钟到点：拉起番茄钟前台服务开始响铃。
 * 即使应用进程此前已被系统回收，只要闹钟还在，这一刻也会准时触发。
 */
public class PomoReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context ctx, Intent intent) {
        if (intent == null || !PomoService.ACTION_FIRE.equals(intent.getAction())) return;
        PomoService.ensureChannels(ctx);
        // 计时已被暂停 / 结束：这次闹钟作废（正常情况下暂停时已取消，这里是双保险）
        SharedPreferences p = PomoService.prefs(ctx);
        if (!p.getBoolean("running", false)) return;
        Intent i = new Intent(ctx, PomoService.class)
                .setAction(PomoService.ACTION_FIRE)
                .putExtra(PomoService.EXTRA_RING_ONLY, intent.getBooleanExtra(PomoService.EXTRA_RING_ONLY, false));
        try {
            ctx.startForegroundService(i);
        } catch (Exception first) {
            // 极端情况（近似闹钟 + 应用被冻结）不允许从前台服务拉起：退化为普通服务
            try {
                ctx.startService(i);
            } catch (Exception second) {
                // 再不行就直接弹出全屏响铃页，由响铃页自己尝试拉起服务
                try {
                    ctx.startActivity(new Intent(ctx, PomoAlarmActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
                } catch (Exception ignored) {
                }
            }
        }
    }
}
