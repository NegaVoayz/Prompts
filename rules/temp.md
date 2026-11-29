---
id: temp
title: Temporary Files
description: Defines where temporary files are created and when task-local cleanup is complete.
activation:
  mode: always
priority: 1000
tags:
  - filesystem
  - cleanup
---

# Temporary Files

When you need to create or write a temporary file, place it under:

- `C:\temp\<project>\<task-identifier>\` on Windows.
- `~/temp/<project>/<task-identifier>/` on WSL or Unix-like systems.

A temporary file is any file that should not be committed to the repository,
except for automatically generated build products.

If the task creates a temporary directory, the task is complete only after that
task's temporary directory has been removed.
