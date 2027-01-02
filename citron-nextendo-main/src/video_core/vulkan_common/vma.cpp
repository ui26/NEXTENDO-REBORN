// SPDX-FileCopyrightText: Copyright 2023 yuzu Emulator Project
// SPDX-License-Identifier: GPL-2.0-or-later

#define VMA_IMPLEMENTATION

#if defined(__ANDROID__) && defined(__clang__)
// VMA 3.1 defines an unused internal swap helper on Android.
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wunused-function"
#endif
#include "video_core/vulkan_common/vma.h"
#if defined(__ANDROID__) && defined(__clang__)
#pragma clang diagnostic pop
#endif
