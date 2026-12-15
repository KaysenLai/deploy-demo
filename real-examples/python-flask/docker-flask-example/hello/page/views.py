import os
import platform
from importlib.metadata import version

from flask import Blueprint, render_template

from config.settings import DEBUG

page = Blueprint("page", __name__, template_folder="templates")


@page.get("/")
def home():
    return render_template(
        "page/home.html",
        flask_ver=version("flask"),
        python_ver=os.getenv("PYTHON_VERSION") or platform.python_version(),
        debug=DEBUG,
    )
