plugins {
    id("com.android.library")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "dev.solsynth.src.islandui.iuf.plugins.webrtc.internal.rtccore"
}

dependencies {
    implementation("io.getstream:stream-webrtc-android:1.3.8")
}
