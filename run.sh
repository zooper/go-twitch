#!/bin/bash

export twitchClientID="2b2qdusxfnuf23k6gcbmg7rhq6bvk6"
export twitchClientSecret="vxjw3pn0jfjftp5h08fkv2p7smlha5"

cd /home/jonsson/dev/private/go/twitch/ && ./twitch

unset twitchClientID
unset twitchClientSecret
