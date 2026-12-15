# project/items/views.py
# 无数据库的 mock 版本：保留表单校验与模板 GET 路由。

# IMPORTS
from types import SimpleNamespace

from flask import Blueprint, flash, redirect, render_template, request, url_for
from flask_login import login_required

from .forms import ItemForm


# CONFIG
items_blueprint = Blueprint('items', __name__, template_folder='templates')


# ROUTES
@items_blueprint.route('/all_items', methods=['GET', 'POST'])
@login_required
def all_items():
    """Render all items page (no database)."""
    return render_template('all_items.html', items=[])


@items_blueprint.route('/add_item', methods=['GET', 'POST'])
@login_required
def add_item():
    form = ItemForm(request.form)
    if request.method == 'POST':
        if form.validate_on_submit():
            flash("Well done! Item validated locally (mock mode, no database write).", 'success')
            return redirect(url_for('home'))
    return render_template('add_item.html', form=form)


@items_blueprint.route('/edit_item/<int:items_id>', methods=['GET', 'POST'])
@login_required
def edit_item(items_id):
    form = ItemForm(request.form)
    if request.method == 'POST':
        if form.validate_on_submit():
            flash("Item validated locally (mock mode, no database write).", 'success')
            return redirect(url_for('home'))
    item = SimpleNamespace(id=items_id, name='', notes='')
    return render_template('edit_item.html', item=item, form=form)


@items_blueprint.route('/delete_item/<int:items_id>', methods=['POST'])
@login_required
def delete_item(items_id):
    flash('Mock mode: delete skipped (no database).', 'info')
    return redirect(url_for('items.all_items'))
