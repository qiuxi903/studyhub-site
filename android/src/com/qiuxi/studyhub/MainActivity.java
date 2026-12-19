package com.qiuxi.studyhub;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.app.DownloadManager;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
import android.webkit.CookieManager;
import android.webkit.DownloadListener;
import android.webkit.JavascriptInterface;
import android.webkit.URLUtil;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.Toast;

/**
 * 非正常学习 Android 客户端：WebView 直连正式服务器，注入 StudyHubApp 标识进入 APP 模式。
 * 网页端检测到 APP 模式后会隐藏「添加到桌面 / 下载APP / 关闭」等网页专用悬浮按钮，
 * B 站等外部链接交给系统浏览器打开，站内视频全屏由 onShowCustomView 接管。
 * <p>
 * 番茄钟由 {@link PomoService} 原生接管：网页通过 StudyHubAndroid 桥接下发「开始 / 暂停」，
 * 原生到点响铃后通过 window.__shPomoPump() 让网页取回事件（见 PomoService 的说明）。
 */
public class MainActivity extends Activity {
    private static final String DEFAULT_URL = "__DEFAULT_URL__";
    private static final String SERVER_HOST = Uri.parse(DEFAULT_URL).getHost();

    /** 网页是否在前台可见：决定番茄钟到点时由网页还是原生来结算、上报 */
    private static volatile boolean pageResumed = false;

    public static boolean isPageResumed() {
        return pageResumed;
    }

    private WebView webView;
    private FrameLayout root;
    private FrameLayout fullscreenContainer;
    private View customView;
    private WebChromeClient.CustomViewCallback customViewCallback;
    private boolean showingOffline = false;

    private final BroadcastReceiver pomoReceiver = new BroadcastReceiver() {
        @Override
        public void onReceive(Context context, Intent intent) {
            pumpPage();
        }
    };

    @SuppressLint("SetJavaScriptEnabled")
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        root = new FrameLayout(this);
        root.setBackgroundColor(Color.parseColor("#0b0b0d"));
        webView = new WebView(this);
        root.addView(webView, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        setContentView(root);

        Window w = getWindow();
        w.setStatusBarColor(Color.parseColor("#0b0b0d"));
        w.setNavigationBarColor(Color.parseColor("#0b0b0d"));

        WebSettings s = webView.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setDatabaseEnabled(true);
        s.setMediaPlaybackRequiresUserGesture(false);
        s.setJavaScriptCanOpenWindowsAutomatically(true);
        s.setLoadWithOverviewMode(true);
        s.setUseWideViewPort(true);
        s.setAllowFileAccess(true);
        s.setMixedContentMode(WebSettings.MIXED_CONTENT_ALWAYS_ALLOW);
        s.setUserAgentString(s.getUserAgentString() + " StudyHubApp/1.1.0");

        try {
            CookieManager cm = CookieManager.getInstance();
            cm.setAcceptCookie(true);
            cm.setAcceptThirdPartyCookies(webView, true);
        } catch (Exception ignored) {
        }

        webView.addJavascriptInterface(new Bridge(), "StudyHubAndroid");

        // Android 13+ 通知需要运行时授权：番茄钟的计时 / 响铃通知都依赖它
        if (Build.VERSION.SDK_INT >= 33
                && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 11);
        }

        webView.setWebChromeClient(new WebChromeClient() {
            @Override
            public void onShowCustomView(View view, CustomViewCallback callback) {
                if (customView != null) {
                    callback.onCustomViewHidden();
                    return;
                }
                customView = view;
                customViewCallback = callback;
                fullscreenContainer = new FrameLayout(MainActivity.this);
                fullscreenContainer.setBackgroundColor(Color.BLACK);
                fullscreenContainer.addView(view, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
                root.addView(fullscreenContainer, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
                webView.setVisibility(View.GONE);
                getWindow().getDecorView().setSystemUiVisibility(
                        View.SYSTEM_UI_FLAG_FULLSCREEN
                                | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                                | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
                                | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
                                | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION
                                | View.SYSTEM_UI_FLAG_LAYOUT_STABLE);
            }

            @Override
            public void onHideCustomView() {
                exitFullscreen();
            }
        });

        webView.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                Uri uri = request.getUrl();
                String scheme = uri.getScheme();
                if (scheme != null && (scheme.equals("http") || scheme.equals("https"))) {
                    String host = uri.getHost();
                    if (host != null && host.equals(SERVER_HOST)) {
                        showingOffline = false;
                        return false;
                    }
                    // B 站等站外链接交给系统浏览器
                    openExternal(uri);
                    return true;
                }
                if (scheme != null && (scheme.equals("intent") || scheme.equals("market") || scheme.equals("mailto") || scheme.equals("tel"))) {
                    try {
                        startActivity(new Intent(Intent.ACTION_VIEW, uri));
                    } catch (Exception ignored) {
                    }
                }
                return true;
            }

            @Override
            public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
                if (request.isForMainFrame()) {
                    Uri u = request.getUrl();
                    if (u != null && "file".equals(u.getScheme())) return;
                    showOffline();
                }
            }

            @Override
            public void onPageFinished(WebView view, String url) {
                if (url != null && !url.startsWith("file:")) {
                    showingOffline = false;
                    // 页面重新加载（例如被系统回收后恢复）：把离线期间原生的番茄钟事件交给它
                    pumpPage();
                }
            }
        });

        webView.setDownloadListener(new DownloadListener() {
            @Override
            public void onDownloadStart(String url, String userAgent, String contentDisposition, String mimetype, long contentLength) {
                // 本站的 APK：走应用内更新（下到私有目录，完成后直接调起系统安装器）
                Uri u = Uri.parse(url);
                if (ApkUpdater.isApk(url, mimetype) && u.getHost() != null && u.getHost().equals(SERVER_HOST)) {
                    ApkUpdater.download(MainActivity.this, url);
                    return;
                }
                try {
                    DownloadManager.Request req = new DownloadManager.Request(Uri.parse(url));
                    String cookie = CookieManager.getInstance().getCookie(url);
                    if (cookie != null) req.addRequestHeader("Cookie", cookie);
                    String fileName = URLUtil.guessFileName(url, contentDisposition, mimetype);
                    req.setTitle(fileName);
                    req.setDescription("非正常学习资源下载");
                    req.setNotificationVisibility(DownloadManager.Request.VISIBILITY_VISIBLE_NOTIFY_COMPLETED);
                    req.setDestinationInExternalPublicDir(Environment.DIRECTORY_DOWNLOADS, fileName);
                    if (mimetype != null) req.setMimeType(mimetype);
                    DownloadManager dm = (DownloadManager) getSystemService(Context.DOWNLOAD_SERVICE);
                    dm.enqueue(req);
                    Toast.makeText(MainActivity.this, "开始下载：" + fileName, Toast.LENGTH_SHORT).show();
                } catch (Exception e) {
                    openExternal(Uri.parse(url));
                }
            }
        });

        webView.loadUrl(DEFAULT_URL);
    }

    /** 让网页取回原生番茄钟在离线期间产生的事件（到点 / 结束 / 已知晓）。 */
    private void pumpPage() {
        if (webView == null || showingOffline) return;
        webView.evaluateJavascript("window.__shPomoPump && window.__shPomoPump()", null);
    }

    private void openExternal(Uri uri) {
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, uri));
        } catch (Exception ignored) {
        }
    }

    private void showOffline() {
        showingOffline = true;
        webView.loadUrl("file:///android_asset/offline.html");
    }

    private void reloadServer() {
        showingOffline = false;
        webView.loadUrl(DEFAULT_URL);
    }

    private void exitFullscreen() {
        customView = null;
        if (fullscreenContainer != null) {
            root.removeView(fullscreenContainer);
            fullscreenContainer = null;
        }
        webView.setVisibility(View.VISIBLE);
        if (customViewCallback != null) {
            customViewCallback.onCustomViewHidden();
            customViewCallback = null;
        }
        getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_VISIBLE);
    }

    class Bridge {
        @JavascriptInterface
        public void reload() {
            runOnUiThread(new Runnable() {
                @Override
                public void run() {
                    reloadServer();
                }
            });
        }

        @JavascriptInterface
        public void pomoStart(String mode, int total, int left) {
            PomoService.send(MainActivity.this, PomoService.ACTION_START, mode, total, left);
        }

        @JavascriptInterface
        public void pomoPause() {
            PomoService.send(MainActivity.this, PomoService.ACTION_PAUSE);
        }

        @JavascriptInterface
        public void pomoStop() {
            PomoService.stopFromWeb(MainActivity.this);
        }

        @JavascriptInterface
        public String pomoState() {
            return PomoService.stateJson(MainActivity.this);
        }

        @JavascriptInterface
        public String pomoTakeEvent() {
            return PomoService.takeEvent(MainActivity.this);
        }
    }

    @Override
    protected void onStart() {
        super.onStart();
        // 网页可见期间，原生的番茄钟事件实时送达；不可见期间事件先暂存，回来时再取
        IntentFilter f = new IntentFilter(PomoService.EVENT_NOTIFY);
        if (Build.VERSION.SDK_INT >= 33) registerReceiver(pomoReceiver, f, Context.RECEIVER_NOT_EXPORTED);
        else registerReceiver(pomoReceiver, f);
    }

    @Override
    protected void onStop() {
        try {
            unregisterReceiver(pomoReceiver);
        } catch (Exception ignored) {
        }
        super.onStop();
    }

    @Override
    protected void onResume() {
        super.onResume();
        pageResumed = true;
        ApkUpdater.resumeInstall(this);
        pumpPage();
    }

    @Override
    protected void onPause() {
        pageResumed = false;
        super.onPause();
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        pumpPage();
    }

    @Override
    public void onBackPressed() {
        if (customView != null) {
            exitFullscreen();
            return;
        }
        if (webView.canGoBack() && !showingOffline) {
            webView.goBack();
        } else {
            super.onBackPressed();
        }
    }

    @Override
    protected void onDestroy() {
        if (webView != null) webView.destroy();
        super.onDestroy();
    }
}
