<ul class="nav nav-tabs">
	<li class="nav-item"><a class="nav-link{% if expand == 'users' %} active{% endif %}" href="/users">Daftar Member</a></li>
	<li class="nav-item"><a class="nav-link{% if expand == 'create_user' %} active{% endif %}" href="/users/create">Tambah Member</a></li>
	{% if user.id is not empty %}
		<li class="nav-item"><a class="nav-link{% if expand == 'show_user' %} active{% endif %}" href="/users/{{ user.id }}">Profil</a></li>
		<li class="nav-item"><a class="nav-link{% if expand == 'update_user' %} active{% endif %}" href="/users/{{ user.id }}/update">Edit Profil</a></li>
	{% endif %}
</ul>
