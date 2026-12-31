package ai.semenov.hegemon

import okhttp3.Dns
import okhttp3.OkHttpClient
import java.net.Inet4Address
import java.net.InetAddress
import java.net.NetworkInterface
import java.net.SocketException
import java.net.UnknownHostException

/** The system knows by itself which way an address at home lies. `studio.local` counts only if it lies there. */
internal fun OkHttpClient.within(near: Any): OkHttpClient = if (near == Here) this else newBuilder().dns(object : Dns {
    override fun lookup(hostname: String) = InetAddress.getAllByName(hostname).filter { it is Inet4Address && it.isSiteLocalAddress }.ifEmpty { throw UnknownHostException(hostname) }
}).build()

/** The networks the computer is in now: Java doesn't say when they change, so it's asked again and again (Main.kt). */
internal data class Networks(val all: Set<String>, /** The ones at home. */ val near: Set<String>) {
    companion object {
        fun now(): Networks = try {
            // Not what containers and virtual machines have among themselves
            val there = NetworkInterface.networkInterfaces().filter { it.isUp && !it.isLoopback && !it.name.startsWith("docker") && !it.name.startsWith("br-") && !it.name.startsWith("veth") && !it.name.startsWith("virbr") }.toList()
            Networks(there.flatMap { i -> i.inetAddresses.toList() }.filter { !it.isLinkLocalAddress }.map { it.hostAddress }.toSet(),
                there.filter { !it.isPointToPoint }.flatMap { i -> i.inetAddresses.toList() }.filter { it is Inet4Address && it.isSiteLocalAddress }.map { it.hostAddress }.toSet())
        } catch (_: SocketException) { Networks(emptySet(), emptySet()) }
    }
}
