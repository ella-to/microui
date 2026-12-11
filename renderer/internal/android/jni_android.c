// JNI glue between Host.java and Go.

#include <android/log.h>
#include <jni.h>
#include <stdlib.h>

#include "_cgo_export.h"
#include "jni_android.h"

static JavaVM *vm;
static jclass host;
static jmethodID mApply, mDefineFont, mTextWidth, mRequestFrame, mStop, mSetClipboard, mDefineImage, mDefineIcon, mRegisterFont;

jint JNI_OnLoad(JavaVM *v, void *reserved) {
  vm = v;
  return JNI_VERSION_1_6;
}

// ---- Java to Go -----------------------------------------------------------------

JNIEXPORT void JNICALL Java_to_ella_microui_Host_nativeStart(JNIEnv *env, jclass cls, jstring zone, jint east) {
  if (!host) {
    host = (*env)->NewGlobalRef(env, cls);
    mApply = (*env)->GetStaticMethodID(env, cls, "apply", "(Ljava/nio/ByteBuffer;)V");
    mDefineFont = (*env)->GetStaticMethodID(env, cls, "defineFont", "(IFIZLjava/lang/String;)F");
    mTextWidth = (*env)->GetStaticMethodID(env, cls, "textWidth", "(ILjava/lang/String;)F");
    mRequestFrame = (*env)->GetStaticMethodID(env, cls, "requestFrame", "()V");
    mRegisterFont = (*env)->GetStaticMethodID(env, cls, "registerFont", "(Ljava/lang/String;Ljava/nio/ByteBuffer;)V");
    mDefineImage = (*env)->GetStaticMethodID(env, cls, "defineImage", "(ILjava/nio/ByteBuffer;)V");
    mDefineIcon = (*env)->GetStaticMethodID(env, cls, "defineIcon", "(ILjava/lang/String;Z)V");
    mSetClipboard = (*env)->GetStaticMethodID(env, cls, "setClipboard", "(Ljava/lang/String;)V");
    mStop = (*env)->GetStaticMethodID(env, cls, "stop", "()V");
  }
  const jchar *name = (*env)->GetStringChars(env, zone, NULL);
  muiGoStart((uint16_t *)name, name ? (*env)->GetStringLength(env, zone) : 0, east);
  if (name) (*env)->ReleaseStringChars(env, zone, name);
}

JNIEXPORT void JNICALL Java_to_ella_microui_Host_nativeEvent(JNIEnv *env, jclass cls, jint kind, jint slot, jfloat a,
                                                             jfloat b, jfloat c, jfloat d, jfloat e, jfloat f) {
  muiGoEvent(kind, slot, a, b, c, d, e, f);
}

JNIEXPORT void JNICALL Java_to_ella_microui_Host_nativeEdit(JNIEnv *env, jclass cls, jint slot, jstring text) {
  const jchar *s = (*env)->GetStringChars(env, text, NULL);
  if (!s) return; // out of memory
  muiGoEdit(slot, (uint16_t *)s, (*env)->GetStringLength(env, text));
  (*env)->ReleaseStringChars(env, text, s);
}

JNIEXPORT jboolean JNICALL Java_to_ella_microui_Host_nativeBack(JNIEnv *env, jclass cls) { return muiGoBack(); }

JNIEXPORT void JNICALL Java_to_ella_microui_Host_nativeFrame(JNIEnv *env, jclass cls) { muiGoFrame(); }

// ---- Go to Java -----------------------------------------------------------------

// check aborts on a Java exception, which would otherwise surface somewhere
// unrelated: one here is a bug in this package.
static void check(JNIEnv *env) {
  if ((*env)->ExceptionCheck(env)) {
    (*env)->ExceptionDescribe(env);
    (*env)->FatalError(env, "microui: exception in Host.java");
  }
}

// ui returns the environment of the UI thread, which is the caller's.
static JNIEnv *ui(void) {
  JNIEnv *env;
  (*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6);
  return env;
}

// callAnywhere calls a static void method from any thread.
static void callAnywhere(jmethodID m) {
  JNIEnv *env;
  if (!host) return;
  if ((*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6) == JNI_OK) {
    (*env)->CallStaticVoidMethod(env, host, m);
    check(env);
    return;
  }
  if ((*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK) return;
  (*env)->CallStaticVoidMethod(env, host, m);
  check(env);
  (*vm)->DetachCurrentThread(vm);
}

void muiRequestFrame(void) { callAnywhere(mRequestFrame); }

void muiStop(void) { callAnywhere(mStop); }

void muiApply(const void *ops, int n) {
  JNIEnv *env = ui();
  jobject buf = (*env)->NewDirectByteBuffer(env, (void *)ops, n);
  (*env)->CallStaticVoidMethod(env, host, mApply, buf);
  check(env);
  // Frames driven by Go callbacks can nest many of these in one JNI call.
  (*env)->DeleteLocalRef(env, buf);
}

double muiDefineFont(int32_t id, double size, int weight, bool italic, const uint16_t *family, int familyLen) {
  JNIEnv *env = ui();
  jstring name = (*env)->NewString(env, family, familyLen);
  double h = (*env)->CallStaticFloatMethod(env, host, mDefineFont, id, (jfloat)size, weight, italic, name);
  check(env);
  (*env)->DeleteLocalRef(env, name);
  return h;
}

void muiRegisterFont(const uint16_t *family, int familyLen, const void *data, int n) {
  JNIEnv *env = ui();
  jstring name = (*env)->NewString(env, family, familyLen);
  jobject buf = (*env)->NewDirectByteBuffer(env, (void *)data, n);
  (*env)->CallStaticVoidMethod(env, host, mRegisterFont, name, buf);
  check(env);
  (*env)->DeleteLocalRef(env, buf);
  (*env)->DeleteLocalRef(env, name);
}

double muiTextWidth(int32_t font, const uint16_t *s, int n) {
  JNIEnv *env = ui();
  jstring str = (*env)->NewString(env, s, n);
  double w = (*env)->CallStaticFloatMethod(env, host, mTextWidth, font, str);
  check(env);
  (*env)->DeleteLocalRef(env, str);
  return w;
}

void muiDefineImage(int32_t id, const void *data, int n) {
  JNIEnv *env = ui();
  jobject buf = (*env)->NewDirectByteBuffer(env, (void *)data, n);
  (*env)->CallStaticVoidMethod(env, host, mDefineImage, id, buf);
  check(env);
  (*env)->DeleteLocalRef(env, buf);
}

void muiDefineIcon(int32_t id, const uint16_t *path, int n, bool solid) {
  JNIEnv *env = ui();
  jstring str = (*env)->NewString(env, path, n);
  (*env)->CallStaticVoidMethod(env, host, mDefineIcon, id, str, solid);
  check(env);
  (*env)->DeleteLocalRef(env, str);
}

void muiSetClipboard(const uint16_t *s, int n) {
  JNIEnv *env = ui();
  jstring str = (*env)->NewString(env, s, n);
  (*env)->CallStaticVoidMethod(env, host, mSetClipboard, str);
  check(env);
  (*env)->DeleteLocalRef(env, str);
}

void muiLog(const char *s) { __android_log_write(ANDROID_LOG_INFO, "microui", s); }
