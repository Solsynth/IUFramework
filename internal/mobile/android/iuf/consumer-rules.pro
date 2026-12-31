# JNI reaches these by name.
-keep class dev.iuf.Host { *; }
-keep class dev.iuf.IUFNative { *; }
-keep class dev.iuf.Native { *; }
# Go loads a native module's Kotlin by its generated object's class.
-keep class * extends dev.iuf.NativeModule { public static ** INSTANCE; }
-keepclassmembers class * { @android.webkit.JavascriptInterface <methods>; }
