<ul class="nav nav-tabs">
	<li class="nav-item"><a class="nav-link{% if expand == 'users' %} active{% endif %}" href="/admin/users">Daftar Member</a></li>
	<li class="nav-item"><a class="nav-link{% if expand == 'create_user' %} active{% endif %}" href="/admin/users/create">Tambah Member</a></li>
	{% if user.id is not empty %}
		<li class="nav-item"><a class="nav-link{% if expand == 'show_user' %} active{% endif %}" href="/admin/users/{{ user.id }}">Profil</a></li>
		<li class="nav-item"><a class="nav-link{% if expand == 'update_user' %} active{% endif %}" href="/admin/users/{{ user.id }}/update">Edit Profil</a></li>
		{% if user.role.name == 'Merchant' %}
			<li class="nav-item"><a class="nav-link{% if expand == 'areas' %} active{% endif %}" href="/admin/users/{{ user.id }}/coverage_areas">Area Operasional</a></li>
			<li class="nav-item"><a class="nav-link{% if expand == 'products' %} active{% endif %}" href="/admin/users/{{ user.id }}/products">Daftar Produk</a></li>
			<li class="nav-item"><a class="nav-link{% if expand == 'sale_packages' %} active{% endif %}" href="/admin/users/{{ user.id }}/sale_packages">Daftar Paket Belanja</a></li>
		{% endif %}
	{% endif %}
</ul>
