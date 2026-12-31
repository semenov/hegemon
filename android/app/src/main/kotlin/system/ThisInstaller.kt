package ai.semenov.hegemon

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.content.pm.PackageInstaller.SessionParams
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.provider.Settings
import java.io.File
import java.io.IOException

class ThisInstaller(private val context: Context) : Installer {
    override fun room(at: File): Long { at.mkdirs(); return at.usableSpace }
    override val allowed get() = context.packageManager.canRequestPackageInstalls()
    override fun ask() = context.startActivity(Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:${context.packageName}")).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))

    override fun fits(apk: File): Boolean {
        val all = context.packageManager
        val new = all.getPackageArchiveInfo(apk.path, PackageManager.GET_SIGNING_CERTIFICATES) ?: return false; val own = all.getPackageInfo(context.packageName, PackageManager.GET_SIGNING_CERTIFICATES)
        val signed = new.signingInfo?.apkContentsSigners?.toSet()
        return new.packageName == own.packageName && new.longVersionCode > own.longVersionCode && (signed == null || signed == own.signingInfo?.apkContentsSigners?.toSet()) // one that couldn't be read is left to Android
    }

    override fun install(apk: File, failed: (String?) -> Unit) {
        val by = context.packageManager.packageInstaller
        try {
            by.mySessions.forEach { try { by.abandonSession(it.sessionId) } catch (_: SecurityException) {} } // of a time before
            val p = SessionParams(SessionParams.MODE_FULL_INSTALL).apply {
                setAppPackageName(context.packageName); setSize(apk.length())
                if (Build.VERSION.SDK_INT >= 31) setRequireUserAction(SessionParams.USER_ACTION_NOT_REQUIRED) // an app may renew itself without a second question
            }
            val id = by.createSession(p); UpdateSaid.failed = failed
            by.openSession(id).use { s ->
                s.openWrite("hegemon", 0, apk.length()).use { out -> apk.inputStream().use { it.copyTo(out) }; s.fsync(out) }
                val flags = PendingIntent.FLAG_UPDATE_CURRENT or if (Build.VERSION.SDK_INT >= 31) PendingIntent.FLAG_MUTABLE else 0 // the system writes its answer into it
                s.commit(PendingIntent.getBroadcast(context, id, Intent(context, UpdateSaid::class.java), flags).intentSender)
            }
        } catch (e: IOException) { failed(UpdateSaid.why(null)); Log.add("update: ${e.brief}") } catch (e: RuntimeException) { failed(UpdateSaid.why(null)); Log.add("update: ${e.brief}") }
    }
}

/** What the system says to an update: a question to be shown, or why it didn't work. That it did nobody hears: the app is ended. */
class UpdateSaid : BroadcastReceiver() {
    override fun onReceive(context: Context, said: Intent) {
        val status = said.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE)
        if (status == PackageInstaller.STATUS_SUCCESS) return
        if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
            @Suppress("DEPRECATION") val question = said.getParcelableExtra<Intent>(Intent.EXTRA_INTENT) ?: return
            context.startActivity(question.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)); return
        }
        Log.add("update: the system's answer is $status")
        failed?.invoke(if (status == PackageInstaller.STATUS_FAILURE_ABORTED) null else why(status))
    }
    companion object {
        @Volatile var failed: ((String?) -> Unit)? = null
        fun why(status: Int?) = when (status) {
            PackageInstaller.STATUS_FAILURE_STORAGE -> tr("There isn't enough space on the phone for the new version.", "На телефоне не хватает места для новой версии.")
            PackageInstaller.STATUS_FAILURE_BLOCKED -> tr("The phone doesn't let the new version be installed: its protection or a rule set on it forbids that.", "Телефон не даёт установить новую версию: это запрещает его защита или заданное на нём правило.")
            else -> tr("Android couldn't install the new version. Try once more.", "Android не смог установить новую версию. Попробуйте ещё раз.")
        }
    }
}
