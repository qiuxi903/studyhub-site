package com.qiuxi.studyhub;

import android.app.Activity;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.SharedPreferences;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.os.Build;
import android.os.Bundle;
import android.view.Gravity;
import android.view.View;
import android.view.Window;
import android.view.WindowManager;
import android.widget.Button;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.TextView;

/**
 * 番茄钟到点的全屏响铃页：锁屏 / 熄屏时由通知的全屏 Intent 拉起，亮屏显示在锁屏之上。
 * 界面为纯色扁平风格（与网站一致），两个操作：我知道了 / 5 分钟后再提醒。
 */
public class PomoAlarmActivity extends Activity {
    private BroadcastReceiver closed;

    private int dp(float v) {
        return Math.round(getResources().getDisplayMetrics().density * v);
    }

    private TextView text(String s, int sp, int color, boolean bold) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(sp);
        t.setTextColor(color);
        t.setGravity(Gravity.CENTER);
        if (bold) t.setTypeface(Typeface.DEFAULT, Typeface.BOLD);
        return t;
    }

    private Button button(String s, int bg, int fg) {
        Button b = new Button(this);
        b.setText(s);
        b.setAllCaps(false);
        b.setTextSize(17);
        b.setTextColor(fg);
        b.setTypeface(Typeface.DEFAULT, Typeface.BOLD);
        b.setBackground(roundRect(bg));
        b.setStateListAnimator(null);
        return b;
    }

    private GradientDrawable roundRect(int color) {
        GradientDrawable d = new GradientDrawable();
        d.setShape(GradientDrawable.RECTANGLE);
        d.setColor(color);
        d.setCornerRadius(dp(999));
        return d;
    }

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        if (Build.VERSION.SDK_INT >= 27) {
            setShowWhenLocked(true);
            setTurnScreenOn(true);
        } else {
            getWindow().addFlags(WindowManager.LayoutParams.FLAG_SHOW_WHEN_LOCKED | WindowManager.LayoutParams.FLAG_TURN_SCREEN_ON);
        }
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        setContentView(buildView());

        closed = new BroadcastReceiver() {
            @Override
            public void onReceive(Context context, Intent intent) {
                finish();
            }
        };
    }

    private View buildView() {
        SharedPreferences p = PomoService.prefs(this);
        String mode = p.getString("mode", "focus");
        boolean ringOnly = p.getBoolean("ringOnly", false) || "remind".equals(mode);
        String title = PomoService.title(mode, ringOnly);
        String sub;
        if (ringOnly) {
            sub = "5 分钟到了，看看要不要继续";
        } else if ("focus".equals(mode)) {
            sub = "这一轮专注已经完成，站起来走走，休息一下眼睛";
        } else {
            sub = "休息结束，准备好开始下一个番茄钟";
        }

        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setGravity(Gravity.CENTER);
        root.setBackgroundColor(Color.parseColor("#0b0b0d"));
        int pad = dp(28);
        root.setPadding(pad, pad, pad, pad);

        ImageView icon = new ImageView(this);
        icon.setImageResource(getApplicationInfo().icon);
        LinearLayout.LayoutParams iconLp = new LinearLayout.LayoutParams(dp(72), dp(72));
        iconLp.gravity = Gravity.CENTER_HORIZONTAL;
        iconLp.bottomMargin = dp(24);
        root.addView(icon, iconLp);

        LinearLayout.LayoutParams titleLp = new LinearLayout.LayoutParams(-1, -2);
        root.addView(text(title, 30, Color.parseColor("#f4f4f6"), true), titleLp);

        TextView subView = text(sub, 15, Color.parseColor("#9b9ba8"), false);
        subView.setLineSpacing(0, 1.6f);
        LinearLayout.LayoutParams subLp = new LinearLayout.LayoutParams(-1, -2);
        subLp.topMargin = dp(12);
        root.addView(subView, subLp);

        Button ok = button("我知道了", Color.parseColor("#5b8cff"), Color.parseColor("#ffffff"));
        ok.setOnClickListener(new View.OnClickListener() {
            @Override
            public void onClick(View v) {
                PomoService.send(PomoAlarmActivity.this, PomoService.ACTION_DISMISS);
                finish();
            }
        });
        LinearLayout.LayoutParams okLp = new LinearLayout.LayoutParams(-1, dp(52));
        okLp.topMargin = dp(40);
        root.addView(ok, okLp);

        Button later = button("5 分钟后再提醒", Color.parseColor("#1d1d23"), Color.parseColor("#f4f4f6"));
        later.setOnClickListener(new View.OnClickListener() {
            @Override
            public void onClick(View v) {
                PomoService.send(PomoAlarmActivity.this, PomoService.ACTION_SNOOZE);
                finish();
            }
        });
        LinearLayout.LayoutParams laterLp = new LinearLayout.LayoutParams(-1, dp(52));
        laterLp.topMargin = dp(12);
        root.addView(later, laterLp);

        // 如果是被兜底路径直接拉起（服务没能在后台启动，计时状态还停在「进行中」），在这里再尝试让服务开始响铃；
        // 正常到点时服务已先结算并开始响铃，这里不会再触发
        if (!p.getBoolean("ringing", false) && p.getBoolean("running", false)) {
            try {
                startForegroundService(new Intent(this, PomoService.class).setAction(PomoService.ACTION_FIRE)
                        .putExtra(PomoService.EXTRA_RING_ONLY, ringOnly));
            } catch (Exception ignored) {
                PomoService.send(this, PomoService.ACTION_FIRE);
            }
        }
        return root;
    }

    @Override
    protected void onStart() {
        super.onStart();
        IntentFilter f = new IntentFilter(PomoService.EVENT_CLOSED);
        if (Build.VERSION.SDK_INT >= 33) registerReceiver(closed, f, Context.RECEIVER_NOT_EXPORTED);
        else registerReceiver(closed, f);
    }

    @Override
    protected void onStop() {
        try {
            unregisterReceiver(closed);
        } catch (Exception ignored) {
        }
        super.onStop();
    }
}
