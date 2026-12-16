#!/usr/bin/env python3

import os
import sys
import glob
from pathlib import Path

# This script fixes the documentation files in the specified directory 
# by adding page_title and description headers if they are missing.
# example usage: docs_fix.py
if __name__ == "__main__":
    directory=".work/databricks/databricks/docs/resources"
    files=glob.glob(f"{directory}/*.md")
    for file_path in files:
        base_name=Path(file_path).stem
        #Open the md file and add headers for page_tile and description
        with open(file_path, 'r', encoding="utf-8") as file:
            lines = file.readlines()

        if any("page_title:" in s for s in lines):
            continue

        lines.insert(1, f"page_title: \"databricks_{base_name} Resource\"\n")
        lines.insert(2, f"description: |-\n")
        lines.pop(3)

        with open(file_path, 'w') as file:
            file.writelines(lines)

        print(f"{base_name} fixed.")
   