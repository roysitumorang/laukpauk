<ul class="nav nav-tabs">
	<li class="nav-item"><a class="nav-link{% if expand == 'group' %} active{% endif %}" href="/product_groups">Group Produk</a></li>
	{% if productGroup.id %}
		<li class="nav-item"><a class="nav-link{% if expand == 'index' %} active{% endif %}" href="/product_group_members/index/group_id:{{ productGroup.id}}">Daftar Produk</a></li>
		<li class="nav-item"><a class="nav-link{% if expand == 'create' %} active{% endif %}" href="/product_group_members/create/product_group_id:{{ productGroup.id}}">Tambah Produk Ke Group</a></li>
	{% endif %}
</ul>
