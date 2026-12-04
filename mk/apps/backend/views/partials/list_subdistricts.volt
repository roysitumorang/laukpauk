<div class="table-responsive">
	<table class="table table-striped align-middle">
		<thead>
			<tr>
				<th class="text-center" width="5%"><b>No</b></th>
				<th class="text-center"><b>Kecamatan</b></th>
				<th class="text-center"><b>#</b></th>
			</tr>
		</thead>
		<tbody>
		{% for subdistrict in subdistricts %}
			<tr>
				<td class="text-end">{{ subdistrict.rank }}</td>
				<td><a href="/admin/villages/index/subdistrict_id:{{ subdistrict.id }}">{{ subdistrict.name }}</a></td>
				<td class="text-center">
					<a href="/admin/subdistricts/update/{{ subdistrict.id }}/city_id:{{ city.id }}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}" title="Update"><i class="fa-solid fa-pencil fa-2x"></i></a>
				</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="3"><i>Belum ada kecamatan</i></td>
			</tr>
		{% endfor %}
		</tbody>
	</table>
</div>
{% if page.last > 1 %}
<nav aria-label="Halaman">
	<ul class="pagination pagination-sm flex-wrap mb-0">
		{% for i in pages %}
		{% if i == page.current %}
		<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
		{% else %}
		<li class="page-item"><a class="page-link" href="/admin/subdistricts/index/city_id:{{ city.id }}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
		{% endif %}
		{% endfor %}
	</ul>
</nav>
{% endif %}
