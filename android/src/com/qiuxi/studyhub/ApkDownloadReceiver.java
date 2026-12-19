package com.qiuxi.studyhub;

import android.app.DownloadManager;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/** 系统下载器完成一次下载：如果是新版 APK，通知 ApkUpdater 进入安装流程。 */
public class ApkDownloadReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context ctx, Intent intent) {
        if (intent == null || !DownloadManager.ACTION_DOWNLOAD_COMPLETE.equals(intent.getAction())) return;
        long id = intent.getLongExtra(DownloadManager.EXTRA_DOWNLOAD_ID, -1);
        if (id >= 0) ApkUpdater.onDownloadDone(ctx, id);
    }
}
