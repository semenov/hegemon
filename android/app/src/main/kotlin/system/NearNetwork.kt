package ai.semenov.hegemon

import android.net.Network
import okhttp3.Dns
import okhttp3.OkHttpClient
import java.io.IOException
import java.net.Inet4Address
import java.net.InetAddress
import java.net.Socket
import java.net.UnknownHostException
import javax.net.SocketFactory

/** What goes straight to a computer goes by the network at home, `near` (LocalNetwork.kt): Android's `Network`. */
internal fun OkHttpClient.within(near: Any): OkHttpClient = (near as? Network)?.let { newBuilder().socketFactory(Within(it)).dns(names(it)).build() } ?: this

/** Its sockets go by this network, also where the phone has gone over to mobile because the Wi-Fi has no internet. */
private class Within(private val network: Network) : SocketFactory() {
    // Not let by a VPN that takes everything: by the way it leaves then
    override fun createSocket() = Socket().apply { try { network.bindSocket(this) } catch (e: IOException) { Log.add("not bound to the local network: ${e.brief}") } }
    override fun createSocket(host: String, port: Int) = createSocket(InetAddress.getByName(host), port)
    override fun createSocket(host: String, port: Int, from: InetAddress, fromPort: Int) = createSocket(host, port)
    override fun createSocket(host: InetAddress, port: Int) = createSocket().apply { connect(java.net.InetSocketAddress(host, port), 4_000) }
    override fun createSocket(host: InetAddress, port: Int, from: InetAddress, fromPort: Int) = createSocket(host, port)
}
/** `studio.local`, which the system finds in the network itself from Android 12 on. Only an address that lies in it counts. */
private fun names(network: Network) = object : Dns {
    override fun lookup(hostname: String) = network.getAllByName(hostname).filter { it is Inet4Address && it.isSiteLocalAddress }.ifEmpty { throw UnknownHostException(hostname) }
}
