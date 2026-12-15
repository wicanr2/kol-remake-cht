package io.github.wicanr2.kolremake.app;

import android.app.Activity;
import android.content.pm.PackageManager;
import android.content.res.AssetManager;
import android.graphics.Color;
import android.graphics.Insets;
import android.os.Build;
import android.os.Bundle;
import android.util.Log;
import android.view.KeyEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.WindowManager;
import android.widget.FrameLayout;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.util.Locale;

import go.Seq;
import io.github.wicanr2.kolremake.mobile.EbitenView;
import io.github.wicanr2.kolremake.mobile.Mobile;

/**
 * 原貌版 Android 外殼（SPEC-047）：把 APK 內的素材解到私有目錄、交給 Go，並轉送暫停與恢復。
 * 素材逐檔核對在 Go 端（mobile.VerifyAssets）；這裡只負責複製。
 */
public class MainActivity extends Activity {
    private static final String TAG = "kol";
    private static final String ROOT = "kol";
    private static final String LIST = "kol-android-assets.tsv";
    private static final String DONE = ".complete";

    private EbitenView view;

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        // gomobile 綁定模式要先交出 Context，Ebitengine 才能經 JNI 讀螢幕密度；
        // 少了這步密度讀成 0，畫面尺寸算成無限大，整個畫面全黑。
        Seq.setContext(getApplicationContext());
        view = new EbitenView(this);
        setContentView(safeFrame(view));

        final File data = new File(getFilesDir(), "assets-" + installStamp());
        final File config = new File(getFilesDir(), "config");
        final String language = Locale.getDefault().toLanguageTag();
        // 模擬器驗收用 `am start --ez log_input true` 把觸控與輸入 token 印到 logcat；正式啟動沒有這個值。
        final boolean logInput = getIntent().getBooleanExtra("log_input", false);
        // 複製約 20 MB 素材，不放在介面執行緒上。
        new Thread(new Runnable() {
            @Override
            public void run() {
                try {
                    // Activity 重建時同一程序可能有兩條解壓執行緒；逐條進行，後到的看到 .complete 就略過。
                    synchronized (MainActivity.class) {
                        extract(data);
                    }
                    Mobile.start(data.getAbsolutePath(), config.getAbsolutePath(), language, logInput);
                } catch (IOException e) {
                    Log.e(TAG, "素材解壓失敗", e);
                }
            }
        }, "kol-assets").start();
    }

    /**
     * 遊戲畫面避開手勢列、狀態列與瀏海（SPEC-047 第 5 節）：外框依系統回報的 WindowInsets 內縮，內縮區留黑。
     * API 30 起改由 App 自己處理內縮（API 35 一律畫到螢幕邊緣），不內縮時手勢列會蓋住遊戲下緣。
     * API 29 以下視窗本來就排在系統列之內，不另外內縮。
     */
    private View safeFrame(View game) {
        FrameLayout frame = new FrameLayout(this);
        frame.setBackgroundColor(Color.BLACK);
        frame.addView(game, new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        if (Build.VERSION.SDK_INT >= 30) {
            getWindow().setDecorFitsSystemWindows(false);
            frame.setOnApplyWindowInsetsListener(new View.OnApplyWindowInsetsListener() {
                @Override
                public WindowInsets onApplyWindowInsets(View v, WindowInsets insets) {
                    Insets edge = insets.getInsets(
                            WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
                    v.setPadding(edge.left, edge.top, edge.right, edge.bottom);
                    Log.i(TAG, "遊戲區內縮 左" + edge.left + " 上" + edge.top + " 右" + edge.right + " 下" + edge.bottom);
                    return insets;
                }
            });
        }
        return frame;
    }

    /**
     * 系統返回鍵與返回手勢交給遊戲（SPEC-047 D7），不結束 Activity。EbitenView 取得焦點時會吃掉所有按鍵，
     * 所以在 Activity 分派前攔下；放開時才送一次。
     */
    @Override
    public boolean dispatchKeyEvent(KeyEvent event) {
        if (event.getKeyCode() == KeyEvent.KEYCODE_BACK) {
            if (event.getAction() == KeyEvent.ACTION_UP && !event.isCanceled()) {
                Mobile.back();
            }
            return true;
        }
        return super.dispatchKeyEvent(event);
    }

    @Override
    @SuppressWarnings("deprecation")
    public void onBackPressed() {
        Mobile.back();
    }

    @Override
    protected void onPause() {
        super.onPause();
        view.suspendGame();
    }

    @Override
    protected void onResume() {
        super.onResume();
        view.resumeGame();
    }

    /** 每次安裝或更新 APK 都換一個目錄，舊目錄在解完新版後刪掉。 */
    @SuppressWarnings("deprecation")
    private long installStamp() {
        try {
            return getPackageManager().getPackageInfo(getPackageName(), 0).lastUpdateTime;
        } catch (PackageManager.NameNotFoundException e) {
            return 0;
        }
    }

    private void extract(File data) throws IOException {
        if (new File(data, DONE).isFile()) {
            Log.i(TAG, "沿用已解的素材 " + data);
            return;
        }
        long started = System.currentTimeMillis();
        Log.i(TAG, "開始解素材到 " + data);
        delete(data);
        AssetManager assets = getAssets();
        copy(assets, ROOT + "/" + LIST, new File(data, LIST));
        BufferedReader list = new BufferedReader(new InputStreamReader(assets.open(ROOT + "/" + LIST), "UTF-8"));
        try {
            String line;
            while ((line = list.readLine()) != null) {
                if (line.isEmpty()) {
                    continue;
                }
                String[] parts = line.split("\t");
                if (parts.length != 3 || parts[2].contains("..")) {
                    throw new IOException("素材清單格式不符：" + line);
                }
                copy(assets, ROOT + "/" + parts[2], new File(data, parts[2]));
            }
        } finally {
            list.close();
        }
        if (!new File(data, DONE).createNewFile()) {
            throw new IOException("無法寫入完成標記");
        }
        File[] siblings = getFilesDir().listFiles();
        if (siblings != null) {
            for (File old : siblings) {
                if (old.getName().startsWith("assets-") && !old.equals(data)) {
                    delete(old);
                }
            }
        }
        Log.i(TAG, "素材已解到 " + data + "，" + (System.currentTimeMillis() - started) + " ms");
    }

    private static void copy(AssetManager assets, String name, File dest) throws IOException {
        File parent = dest.getParentFile();
        if (parent != null && !parent.isDirectory() && !parent.mkdirs()) {
            throw new IOException("無法建立目錄：" + parent);
        }
        InputStream in = assets.open(name, AssetManager.ACCESS_STREAMING);
        try {
            OutputStream out = new FileOutputStream(dest);
            try {
                byte[] buf = new byte[1 << 16];
                int n;
                while ((n = in.read(buf)) > 0) {
                    out.write(buf, 0, n);
                }
            } finally {
                out.close();
            }
        } finally {
            in.close();
        }
    }

    private static void delete(File f) {
        File[] children = f.listFiles();
        if (children != null) {
            for (File c : children) {
                delete(c);
            }
        }
        f.delete();
    }
}
