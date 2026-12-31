#pragma once

#include <stdbool.h>
#include <stddef.h>

enum {
    FTEOpenWindow = 1,
    FTEOpenLink,
    FTECopyLink,
    FTEAddFiles,
    FTEAddFolder,
    FTEStop,
    FTEQuit,
    FTECopyLocal,
    FTEStart,
};

enum {
    FTETrayLive      = 1 << 0,
    FTETrayCopyLocal = 1 << 1,
    FTETrayStart     = 1 << 2,
    FTETrayStop      = 1 << 3,
    FTETrayPreparing = 1 << 4,
    FTETrayError     = 1 << 5,
};

void fteTrayCreate(const void *bytes, size_t length);
void fteTrayUpdate(const char *content, const char *activity, int state);
void fteTrayCopyFeedback(bool success);
void fteTrayLabels(const char *json);
void fteTrayApproval(const char *json);
