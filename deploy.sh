#!/bin/bash
git stash
git pull
docker restart sampleapi
docker restart nginx-proxy