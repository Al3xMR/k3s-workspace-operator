#!/bin/bash
set -e

rm -f /tmp/.X1-lock /tmp/.X11-unix/X1
vncserver :1 -select-de xfce -disableBasicAuth
exec tail -F /home/estudiante/.vnc/*.log
