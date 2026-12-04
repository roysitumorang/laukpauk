<div class="table-responsive">
	<table class="table table-striped align-middle">
		<thead>
			<tr>
				<th class="text-center" width="5%">No</th>
				<th class="text-center">Kelurahan</th>
				<th class="text-center">#</th>
			</tr>
		</thead>
		<tbody>
		{% for village in villages %}
			<tr>
				<td class="text-end">{{ village.rank }}</td>
				<td>{{ village.name }}</td>
				<td class="text-center">
					<a href="/admin/villages/update/{{ village.id }}/subdistrict_id:{{ subdistrict.id }}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}" title="Update"><i class="fa-solid fa-pencil fa-2x"></i></a>
				</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="3"><i>Belum ada kelurahan</i></td>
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
		<li class="page-item"><a class="page-link" href="/admin/villages/index/subdistrict_id:{{ subdistrict.id }}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
		{% endif %}
		{% endfor %}
	</ul>
</nav>
{% endif %}
