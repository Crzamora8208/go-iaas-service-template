#!/bin/bash
exec gpg --batch --yes --pinentry-mode loopback --passphrase 'axelia' "$@"
