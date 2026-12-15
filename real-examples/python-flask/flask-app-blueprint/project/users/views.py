# project/users/views.py
# 无数据库/无外部邮件的 mock 版本：保留表单校验与模板 GET 路由。

# IMPORTS
from flask import Blueprint, abort, current_app, flash, redirect, render_template, request, url_for
from flask_login import current_user, login_required, logout_user
from itsdangerous import BadSignature, URLSafeTimedSerializer

from .forms import RegisterForm, LoginForm, EmailForm, PasswordForm


# CONFIG
users_blueprint = Blueprint('users', __name__, template_folder='templates')


# ROUTES
@users_blueprint.route('/register', methods=['GET', 'POST'])
def register():
    form = RegisterForm(request.form)
    if request.method == 'POST':
        if form.validate_on_submit():
            flash("Mock mode: registration succeeded locally (no database write).", 'success')
            return redirect(url_for('home'))
    return render_template('register.html', form=form)


@users_blueprint.route('/login', methods=['GET', 'POST'])
def login():
    form = LoginForm(request.form)
    if request.method == 'POST':
        if form.validate_on_submit():
            flash("Mock mode: credentials validated locally (no database lookup).", 'info')
            return redirect(url_for('users.login'))
        message = "Error! Incorrect login credentials."
        flash(message, 'danger')
    return render_template('login.html', form=form)


@users_blueprint.route('/user_profile', methods=['GET', 'POST'])
@login_required
def user_profile():
    return render_template('user_profile.html')


@users_blueprint.route('/confirm/<token>')
def confirm_email(token):
    try:
        confirm_serializer = URLSafeTimedSerializer(current_app.config['SECRET_KEY'])
        confirm_serializer.loads(token, salt='email-confirmation-salt', max_age=3600)
    except BadSignature:
        message = "The confirmation link is invalid or has expired."
        flash(message, 'danger')
        return redirect(url_for('users.login'))

    message = "Thank you for confirming your email address!"
    flash(message, 'success')
    return redirect(url_for('home'))


@users_blueprint.route('/reset', methods=["GET", "POST"])
def reset():
    form = EmailForm()
    if form.validate_on_submit():
        flash("Mock mode: password reset email skipped (no mail server).", 'info')
        return redirect(url_for('users.login'))

    return render_template('password_reset_email.html', form=form)


@users_blueprint.route('/reset/<token>', methods=["GET", "POST"])
def reset_with_token(token):
    try:
        password_reset_serializer = URLSafeTimedSerializer(current_app.config['SECRET_KEY'])
        password_reset_serializer.loads(token, salt='password-reset-salt', max_age=3600)
    except BadSignature:
        message = "The password reset link is invalid or has expired."
        flash(message, 'danger')
        return redirect(url_for('users.login'))

    form = PasswordForm()

    if form.validate_on_submit():
        message = "Your password has been updated!"
        flash(message, 'success')
        return redirect(url_for('users.login'))

    return render_template('reset_password_with_token.html', form=form, token=token)


@users_blueprint.route('/admin_view_users')
@login_required
def admin_view_users():
    if getattr(current_user, 'role', None) != 'admin':
        abort(403)
    return render_template('admin_view_users.html', users=[])


@users_blueprint.route('/admin_dashboard')
@login_required
def admin_dashboard():
    if getattr(current_user, 'role', None) != 'admin':
        abort(403)
    return render_template('admin_dashboard.html', users=[], kpi_mau=0, kpi_total_confirmed=0, kpi_mau_percentage=0)


@users_blueprint.route('/logout', methods=['POST'])
@login_required
def logout():
    logout_user()
    message = "Goodbye! You are now logged out."
    flash(message, 'info')
    return redirect(url_for('users.login'))


@users_blueprint.route('/password_change', methods=["GET", "POST"])
@login_required
def user_password_change():
    form = PasswordForm()
    if request.method == 'POST':
        if form.validate_on_submit():
            message = "Password has been updated!"
            flash(message, 'success')
            return redirect(url_for('users.user_profile'))

    return render_template('password_change.html', form=form)


@users_blueprint.route('/email_change', methods=["GET", "POST"])
@login_required
def user_email_change():
    form = EmailForm()
    if request.method == 'POST':
        if form.validate_on_submit():
            message = "Mock mode: email changed locally (no database or mail server)."
            flash(message, 'success')
            return redirect(url_for('users.user_profile'))
    return render_template('email_change.html', form=form)
