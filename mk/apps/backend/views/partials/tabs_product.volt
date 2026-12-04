<ul class="nav nav-tabs">
	<li class="nav-item"><a class="nav-link" href="/admin/products">Daftar Produk</a></li>
	<li class="nav-item"><a class="nav-link{% if activeTab == 'product' %} active{% endif %}" href="/admin/products/{{ product.id }}/update">Produk</a></li>
	{% if product.id %}
		<li class="nav-item"><a class="nav-link{% if activeTab == 'merchants' %} active{% endif %}" href="/admin/products/{{ product.id }}/merchants">Daftar Merchant</a></li>
	{% endif %}
</ul>
