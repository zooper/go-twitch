#!/bin/bash
export matrixRoom="!BAIJRb4XhnXeoq5Z:matrix.kernel-panic.lol"
export matrixToken="fcGLabJ7F0hyRAQ2yBfg6aKijp6P7TvHgB34PtAChyQ"
export matrixUrl="https://matrix.kernel-panic.lol"

export twitchClientID="2b2qdusxfnuf23k6gcbmg7rhq6bvk6"
export twitchClientSecret="vxjw3pn0jfjftp5h08fkv2p7smlha5"

cd /Users/jonsson/dev/private/go/twitch/ && ./twitch

unset matrixRoom
unset matrixToken
unset matrixUrl
unset twitchClientID
unset twitchClientSecret
