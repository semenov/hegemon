package probe
import ai.onnxruntime.*
import android.content.Context
import android.os.Debug
import android.system.Os
import java.io.File
import java.nio.*

// The heavy graph alone: a step hears 640 ms. States are zeros at first, then handed on by their order.
fun asr(ctx: Context, file: String, threads: Int, say: (String) -> Unit) {
  val env = OrtEnvironment.getEnvironment(); val path = File(ctx.getExternalFilesDir(null), file).path
  val t0 = System.nanoTime()
  val s = env.createSession(path, OrtSession.SessionOptions().apply { setIntraOpNumThreads(threads) })
  say("$file threads $threads load ms ${(System.nanoTime() - t0) / 1000000}")
  for ((k, i) in s.inputInfo) { val t = i.info as TensorInfo; if (k == s.inputNames.first() || t.type != OnnxJavaType.FLOAT || t.shape.any { it < 0 }) say("in $k ${t.type} ${t.shape.toList()}") }
  say("inputs ${s.numInputs} outputs ${s.numOutputs} first out ${s.outputNames.take(3)}")
  val times = ArrayList<Long>(); val cpu = ArrayList<Long>()
  val ins = s.inputInfo.mapValues { (k, i) -> val t = i.info as TensorInfo; val sh = t.shape.map { if (it < 0) 32L else it }.toLongArray(); val n = sh.fold(1L) { a, b -> a * b }.toInt()
    when (t.type) { OnnxJavaType.FLOAT -> OnnxTensor.createTensor(env, FloatBuffer.wrap(FloatArray(n) { java.util.Random(it.toLong()).nextFloat() - .5f }), sh); OnnxJavaType.INT64 -> OnnxTensor.createTensor(env, LongBuffer.wrap(LongArray(n) { if (k == "position") 64L else 32L }), sh)
      OnnxJavaType.INT32 -> OnnxTensor.createTensor(env, IntBuffer.allocate(n), sh); OnnxJavaType.BOOL -> OnnxTensor.createTensor(env, ByteBuffer.allocateDirect(n), sh, OnnxJavaType.BOOL); else -> error("type ${t.type}") } }
  repeat(24) { val t = System.nanoTime(); val c = android.os.Process.getElapsedCpuTime(); s.run(ins).use { }; times += System.nanoTime() - t; cpu += android.os.Process.getElapsedCpuTime() - c }
  val m = Debug.MemoryInfo(); Debug.getMemoryInfo(m)
  say("step ms median ${times.drop(4).sorted()[10] / 1e6} worst ${times.drop(4).max() / 1e6} first ${times[0] / 1e6} cpu ms ${cpu.drop(4).average()} (hears 640 ms); PSS MB ${m.totalPss / 1024} private ${m.totalPrivateDirty / 1024}")
  s.close()
}
