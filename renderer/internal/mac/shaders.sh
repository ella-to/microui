#!/bin/sh
# Puts shaders.metal into a header, so that programs need no file of it. Run
# this after changing it.
cd "$(dirname "$0")"
{
  echo '// Made from shaders.metal by shaders.sh. Do not edit.'
  echo 'static const char muiShaders[] ='
  sed 's/\\/\\\\/g; s/"/\\"/g; s/^/    "/; s/$/\\n"/' shaders.metal
  echo '    ;'
} > shaders_darwin.h
