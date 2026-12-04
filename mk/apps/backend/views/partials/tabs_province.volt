<ul class="nav nav-tabs">
	<li class="nav-item"><a class="nav-link{% if activeTab == 'provinces' %} active{% endif %}" href="/admin/provinces">Propinsi</a></li>
	{% if in_array(activeTab, ['cities', 'subdistricts', 'villages']) %}
		<li class="nav-item"><a class="nav-link{% if activeTab == 'cities' %} active{% endif %}" href="/admin/cities/index/province_id:{{ province.id }}">Kabupaten / Kota</a></li>
		{% if in_array(activeTab, ['subdistricts', 'villages']) %}
			<li class="nav-item"><a class="nav-link{% if activeTab == 'subdistricts' %} active{% endif %}" href="/admin/subdistricts/index/city_id:{{ city.id }}">Kecamatan</a></li>
			{% if activeTab == 'villages' %}
				<li class="nav-item"><a class="nav-link active" aria-current="page" href="#villages">Kelurahan</a></li>
			{% endif %}
		{% endif %}
	{% endif %}
</ul>
