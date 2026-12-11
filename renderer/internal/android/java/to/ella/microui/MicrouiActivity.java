package to.ella.microui;

import android.app.Activity;
import android.content.res.Configuration;
import android.os.Bundle;

/** The app: one full-window surface drawn by the Go program in libmicroui.so. */
public class MicrouiActivity extends Activity {
    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        System.loadLibrary("microui");
        Host.attach(this);
    }

    @Override
    public void onConfigurationChanged(Configuration c) {
        super.onConfigurationChanged(c);
        Host.appearance();
    }

    @Override
    protected void onResume() {
        super.onResume();
        Host.requestFrame();
    }

    @Override
    @SuppressWarnings("deprecation") // what replaces it needs Android 13
    public void onBackPressed() {
        if (!Host.nativeBack()) {
            super.onBackPressed();
        }
    }

    @Override
    protected void onDestroy() {
        Host.detach(this);
        super.onDestroy();
    }
}
