// Package android is the Android host: it shows a scene as android.view.Views.
//
// java/ holds the activity and the views, which cmd/microui compiles into the
// app; a Gradle project can use the directory as a source root instead.
// jni_android.c connects them to Go. Everything but requestFrame and stop
// happens on Android's UI thread.
package android
