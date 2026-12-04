<div class="table-responsive">
	<table class="table table-striped align-middle">
		<thead>
			<tr>
				<th class="text-center" width="5%"><b>No</b></th>
				<th class="text-center"><b>Kabupaten / Kota</b></th>
				<th class="text-center"><b>#</b></th>
			</tr>
		</thead>
		<tbody>
		{% for city in cities %}
			<tr>
				<td class="text-end">{{ city.rank }}</td>
				<td><a href="/admin/subdistricts/index/city_id:{{ city.id }}">{{ city.type }} {{ city.name }}</a></td>
				<td class="text-center">
					<a href="/admin/cities/update/{{ city.id }}/province_id:{{ province.id }}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}" title="Update"><i class="fa-solid fa-pencil fa-2x"></i></a>
				</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="3"><i>Belum ada kabupaten / kota</i></td>
			</tr>
		{% endfor %}
		</tbody>
	</table>
</div>
{% if pagination.last > 1 %}
<nav aria-label="Halaman">
	<ul class="pagination pagination-sm flex-wrap mb-0">
		{% for i in pages %}
		{% if i == pagination.current %}
		<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
		{% else %}
		<li class="page-item"><a class="page-link" href="/admin/cities/index/province_id:{{ province.id }}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
		{% endif %}
		{% endfor %}
	</ul>
</nav>
{% endif %}
