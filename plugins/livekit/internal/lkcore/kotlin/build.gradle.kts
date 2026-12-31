plugins {
    id("com.android.library")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "dev.solsynth.src.islandui.iuf.plugins.livekit.internal.lkcore"
}

dependencies {
    implementation("io.livekit:livekit-android:2.11.0")
}
