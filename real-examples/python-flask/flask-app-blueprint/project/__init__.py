import os

from flask import Flask, render_template
from flask_login import login_required
from flask_wtf.csrf import CSRFError

from project.extensions import bcrypt, csrf, login_manager


def _get_config_object(config_object=None):
    return config_object or os.environ.get("APP_SETTINGS", "config.DevelopmentConfig")


def create_app(config_object=None, config_overrides=None):
    app = Flask(__name__, instance_relative_config=True)
    app.json.sort_keys = False
    app.json.compact = True
    app.config.from_object(_get_config_object(config_object))

    if config_overrides:
        app.config.update(config_overrides)

    bcrypt.init_app(app)
    csrf.init_app(app)
    login_manager.init_app(app)

    from project.users.views import users_blueprint
    from project.items.views import items_blueprint
    from project.mock.views import mock_blueprint

    app.register_blueprint(users_blueprint)
    app.register_blueprint(items_blueprint)
    app.register_blueprint(mock_blueprint)

    register_routes(app)
    register_error_handlers(app)

    return app


@login_manager.user_loader
def load_user(user_id):
    """No database is configured, so no session user can be loaded."""
    return None


def register_routes(app):
    @app.route("/", methods=["GET", "POST"])
    @login_required
    def home():
        """Render homepage."""
        return render_template("home.html", items=[])


def register_error_handlers(app):
    @app.errorhandler(CSRFError)
    def handle_csrf_error(error):
        return render_template("400.html", error_message=error.description), 400

    @app.errorhandler(400)
    def bad_request(error):
        description = getattr(error, "description", "Bad request.")
        return render_template("400.html", error_message=description), 400

    @app.errorhandler(404)
    def page_not_found(error):
        return render_template("404.html"), 404

    @app.errorhandler(403)
    def page_forbidden(error):
        return render_template("403.html"), 403

    @app.errorhandler(410)
    def page_gone(error):
        return render_template("410.html"), 410


app = create_app()
