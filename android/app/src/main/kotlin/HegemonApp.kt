package ai.semenov.hegemon

import android.app.Application
import android.content.Context
import android.content.res.Configuration
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge

class HegemonApp : Application() {
    override fun onCreate() {
        super.onCreate()
        Language.start(this)
        ServerText.source = { assets.open("russian.json").bufferedReader().use { it.readText() } }
    }

    /** The system's language may change while the app lives, ours too, in the system's settings. */
    override fun onConfigurationChanged(newConfig: Configuration) {
        super.onConfigurationChanged(newConfig)
        Language.look(this)
    }
}

class MainActivity : ComponentActivity() {
    /** What Android draws itself (Copy, Paste) speaks our language too. */
    override fun attachBaseContext(base: Context) = super.attachBaseContext(Language.dress(base))

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val clear = SystemBarStyle.dark(android.graphics.Color.TRANSPARENT)
        enableEdgeToEdge(clear, clear)
        setContent { Look { StartPage() } }
    }
}
